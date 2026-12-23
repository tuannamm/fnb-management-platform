// Package access is the single permission check (T1-Q02.2). Every route names its permission in the OpenAPI file.
package access

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"fnb/server/internal/core/apierror"
)

// Permission is "resource.action", such as "orders.view" (BR-481, BR-483).
type Permission string

// Public marks a route that needs no sign-in.
const Public Permission = "public"

type Kind string

const (
	Organization Kind = "organization"
	Brand        Kind = "brand"
	Branch       Kind = "branch"
	Warehouse    Kind = "warehouse"
)

// Unit is one organization, brand, branch or warehouse. It is both the scope of a grant and the managing unit of a record (BR-522).
type Unit struct {
	Kind Kind
	ID   uuid.UUID
}

func (u Unit) String() string { return string(u.Kind) + ":" + u.ID.String() }

// Grant is one active role assignment. Grants are never merged with each other (BR-471).
type Grant struct {
	Role        string
	Permissions []Permission
	Scope       Unit
}

// Actor is the signed-in person in the selected organization.
type Actor struct {
	AccountID      uuid.UUID
	OrganizationID uuid.UUID
	Grants         []Grant
}

// ActorReader reads the actor of a request from the database on every call, so a revoked right ends at the next request.
type ActorReader interface {
	Actor(ctx context.Context, c *gin.Context) (Actor, error)
}

// Refusal describes a refused request for the log (BR-515).
type Refusal struct {
	Actor      Actor
	Permission Permission
	ObjectID   uuid.UUID // the record in the path, when there is one
	Reason     string
	RequestID  string
}

// Table maps "METHOD /path/:id" to the permission of that route.
type Table map[string]Permission

var pathParameter = regexp.MustCompile(`\{([^}]+)\}`)

// FromSpec reads x-permission of every operation. It fails and names the route when one is missing.
func FromSpec(spec *openapi3.T, prefix string) (Table, error) {
	table := Table{}
	for path, item := range spec.Paths.Map() {
		for method, operation := range item.Operations() {
			permission, _ := operation.Extensions["x-permission"].(string)
			if permission == "" {
				return nil, fmt.Errorf("access: %s %s names no x-permission", method, path)
			}
			table[method+" "+prefix+pathParameter.ReplaceAllString(path, ":$1")] = Permission(permission)
		}
	}
	return table, nil
}

// CheckRoutes fails and names the route when the engine serves one that is not in the table.
func CheckRoutes(routes gin.RoutesInfo, table Table) error {
	for _, route := range routes {
		if table[route.Method+" "+route.Path] == "" {
			return fmt.Errorf("access: route %s %s is not in the OpenAPI file", route.Method, route.Path)
		}
	}
	return nil
}

// Guard refuses a request unless the actor holds the permission of the route in some scope.
func Guard(table Table, actors ActorReader, onRefusal func(context.Context, Refusal)) gin.HandlerFunc {
	return func(c *gin.Context) {
		permission := table[c.Request.Method+" "+c.FullPath()]
		if c.FullPath() == "" || permission == Public { // no such route: the engine answers not_found
			return
		}
		actor, err := actors.Actor(c.Request.Context(), c)
		if err != nil {
			apierror.Write(c, err)
			return
		}
		c.Set(actorKey, actor)
		if err := actor.may(permission); err != nil {
			apierror.Write(c, err)
		}
		c.Next()
		// The handler may refuse as well. A hidden record and a missing one get the same answer and the same entry.
		if code := c.GetString(apierror.CodeKey); code == apierror.NotAllowed.Code || code == apierror.NotFound.Code {
			object, _ := uuid.Parse(c.Param("id"))
			onRefusal(c.Request.Context(), Refusal{Actor: actor, Permission: permission, ObjectID: object, Reason: code, RequestID: c.GetString(apierror.RequestIDKey)})
		}
	}
}

const actorKey = "actor"

// ActorOf returns the actor that Guard checked.
func ActorOf(c *gin.Context) Actor {
	actor, _ := c.Get(actorKey)
	a, _ := actor.(Actor)
	return a
}

// Scopes returns the units in which the actor holds the permission.
func (a Actor) Scopes(p Permission) []Unit {
	var units []Unit
	for _, g := range a.Grants {
		if slices.Contains(g.Permissions, p) {
			units = append(units, g.Scope)
		}
	}
	return units
}

// may decides about a route before any record is known.
func (a Actor) may(p Permission) error {
	switch {
	case len(a.Scopes(p)) > 0:
		return nil
	case len(a.Scopes(p.view())) > 0:
		return apierror.NotAllowed
	}
	return apierror.NotFound
}

// view is the permission to see the same resource.
func (p Permission) view() Permission {
	resource, _, _ := strings.Cut(string(p), ".")
	return Permission(resource + ".view")
}

// Using returns the grant that allows the permission for this record. The log names it (BR-515).
func (a Actor) Using(p Permission, managing Unit) (Grant, bool) {
	for _, g := range a.Grants {
		// shortcut: a brand scope does not yet cover its branches, add this with brands in part 2
		if slices.Contains(g.Permissions, p) && (g.Scope == managing || g.Scope == Unit{Organization, a.OrganizationID}) {
			return g, true
		}
	}
	return Grant{}, false
}

// Check decides about one record: nil when allowed, not_allowed when the actor may only see it, not_found otherwise.
func (a Actor) Check(p Permission, managing Unit) error {
	if _, ok := a.Using(p, managing); ok {
		return nil
	}
	if _, ok := a.Using(p.view(), managing); ok {
		return apierror.NotAllowed
	}
	return apierror.NotFound
}
