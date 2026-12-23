package access

import (
	"errors"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"fnb/server/internal/core/apierror"
)

func readSpec(t *testing.T, text string) *openapi3.T {
	t.Helper()
	spec, err := openapi3.NewLoader().LoadFromData([]byte("openapi: 3.0.3\ninfo: { title: t, version: '1' }\npaths:\n" + text))
	if err != nil {
		t.Fatal(err)
	}
	return spec
}

func TestTC0_11_BR472_BR481_RouteWithoutPermissionFails(t *testing.T) {
	const responses = "responses: { default: { description: any } }"

	t.Run("every operation is read", func(t *testing.T) {
		table, err := FromSpec(readSpec(t, `
  /health:
    get: { x-permission: public, `+responses+` }
  /notes/{id}:
    parameters: [{ name: id, in: path, required: true, schema: { type: string } }]
    get: { x-permission: notes.view, `+responses+` }
    patch: { x-permission: notes.edit, `+responses+` }
`), "/api/v1")
		if err != nil {
			t.Fatal(err)
		}
		want := Table{"GET /api/v1/health": Public, "GET /api/v1/notes/:id": "notes.view", "PATCH /api/v1/notes/:id": "notes.edit"}
		if !maps.Equal(table, want) {
			t.Errorf("table = %v, want %v", table, want)
		}
	})

	for name, permission := range map[string]string{"missing": "", "empty": `x-permission: "", `} {
		t.Run("x-permission is "+name, func(t *testing.T) {
			_, err := FromSpec(readSpec(t, `
  /notes:
    get: { x-permission: notes.view, `+responses+` }
    delete: { `+permission+responses+` }
`), "/api/v1")
			wantRouteNamed(t, err, "DELETE", "/notes")
		})
	}

	t.Run("engine serves an undeclared route", func(t *testing.T) {
		table := Table{"GET /api/v1/notes": "notes.view"}
		declared := gin.RouteInfo{Method: http.MethodGet, Path: "/api/v1/notes"}
		if err := CheckRoutes(gin.RoutesInfo{declared}, table); err != nil {
			t.Errorf("declared route refused: %v", err)
		}
		err := CheckRoutes(gin.RoutesInfo{declared, {Method: http.MethodDelete, Path: "/api/v1/notes"}}, table)
		wantRouteNamed(t, err, "DELETE", "/api/v1/notes")
	})
}

func wantRouteNamed(t *testing.T, err error, method, path string) {
	t.Helper()
	if err == nil {
		t.Fatalf("no error for %s %s, which has no permission", method, path)
	}
	if !strings.Contains(err.Error(), method) || !strings.Contains(err.Error(), path) {
		t.Errorf("error %q does not name %s %s", err, method, path)
	}
}

func TestTC0_13_BR471_GrantsAreNeverCombined(t *testing.T) {
	org, otherOrg := uuid.New(), uuid.New()
	cn01, cn02 := Unit{Branch, uuid.New()}, Unit{Branch, uuid.New()}
	whole := Unit{Organization, org}
	view, edit := []Permission{"notes.view"}, []Permission{"notes.edit"}

	for _, tc := range []struct {
		name   string
		grants []Grant
		ask    Permission
		unit   Unit
		want   error
	}{
		{"edit in its own scope", []Grant{{"a", view, cn01}, {"b", edit, cn02}}, "notes.edit", cn02, nil},
		{"edit at the branch that is only viewable", []Grant{{"a", view, cn01}, {"b", edit, cn02}}, "notes.edit", cn01, apierror.NotAllowed},
		{"view at the branch of the edit role", []Grant{{"a", view, cn01}, {"b", edit, cn02}}, "notes.view", cn02, apierror.NotFound},
		{"record of another branch", []Grant{{"a", edit, cn02}}, "notes.edit", cn01, apierror.NotFound},
		{"view of another resource does not count", []Grant{{"a", []Permission{"orders.view"}, cn01}}, "notes.edit", cn01, apierror.NotFound},
		{"organization scope covers a branch", []Grant{{"a", edit, whole}}, "notes.edit", cn01, nil},
		{"organization scope covers a record of the organization", []Grant{{"a", edit, whole}}, "notes.edit", whole, nil},
		{"branch scope does not cover a record of the organization", []Grant{{"a", edit, cn01}}, "notes.edit", whole, apierror.NotFound},
		{"organization scope of another organization", []Grant{{"a", edit, Unit{Organization, otherOrg}}}, "notes.edit", cn01, apierror.NotFound},
		{"no grant", nil, "notes.view", cn01, apierror.NotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor := Actor{AccountID: uuid.New(), OrganizationID: org, Grants: tc.grants}
			if got := actor.Check(tc.ask, tc.unit); !errors.Is(got, tc.want) {
				t.Errorf("Check(%s) = %v, want %v", tc.ask, got, tc.want)
			}
		})
	}
}

func TestTC0_08_BR522_UnitsOfDifferentKindsDoNotMatch(t *testing.T) {
	id := uuid.New()
	kinds := []Kind{Organization, Brand, Branch, Warehouse}
	for _, held := range kinds {
		for _, managing := range kinds {
			actor := Actor{OrganizationID: uuid.New(), Grants: []Grant{{"a", []Permission{"notes.view", "notes.edit"}, Unit{held, id}}}}
			var want error
			if held != managing {
				want = apierror.NotFound
			}
			if got := actor.Check("notes.edit", Unit{managing, id}); !errors.Is(got, want) {
				t.Errorf("scope %s, record of %s with the same id: %v, want %v", held, managing, got, want)
			}
		}
	}
}
