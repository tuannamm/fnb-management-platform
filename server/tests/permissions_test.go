package tests

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"fnb/server/internal/app"
	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
)

func TestTC0_08_BR522_BR527_RecordOfAnotherBranchIsNotFound(t *testing.T) {
	t.Parallel()
	may := newCafe()
	path := "/notes/" + addNote(t, may, may.cn01, "CN01").String()
	atCN01 := may.person(grant(may.cn01, "notes.view"))
	atCN02 := may.person(grant(may.cn02, "notes.view", "notes.edit", "notes.approve"))
	api := newClient(t, atCN01, atCN02)

	wantStatus(t, api.call(t, atCN01, http.MethodGet, path, ""), http.StatusOK)
	wantError(t, api.call(t, atCN02, http.MethodGet, path, ""), apierror.NotFound)
	wantError(t, api.call(t, atCN02, http.MethodPatch, path, `{"title":"x"}`), apierror.NotFound)
	wantError(t, api.call(t, atCN02, http.MethodPost, path+"/approve", ""), apierror.NotFound)
}

func TestTC0_09_BR488_ListAndTotalHoldOnlyTheScope(t *testing.T) {
	t.Parallel()
	may := newCafe()
	for range 12 {
		addNote(t, may, may.cn01, "CN01")
	}
	for range 8 {
		addNote(t, may, may.cn02, "CN02")
	}
	for _, tc := range []struct {
		name       string
		grants     []access.Grant
		cn01, cn02 int
	}{
		{"scope CN01", []access.Grant{grant(may.cn01, "notes.view")}, 12, 0},
		{"view at CN01 and edit at CN02", []access.Grant{grant(may.cn01, "notes.view"), grant(may.cn02, "notes.edit")}, 12, 0},
		{"view at both branches", []access.Grant{grant(may.cn01, "notes.view"), grant(may.cn02, "notes.view")}, 12, 8},
		{"scope organization", []access.Grant{grant(may.whole, "notes.view")}, 12, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			who := may.person(tc.grants...)
			w := newClient(t, who).call(t, who, http.MethodGet, "/notes", "")
			wantStatus(t, w, http.StatusOK)
			list := decode[struct {
				Items []struct{ Title string }
				Total int
			}](t, w)
			rows := map[string]int{}
			for _, item := range list.Items {
				rows[item.Title]++
			}
			if rows["CN01"] != tc.cn01 || rows["CN02"] != tc.cn02 || list.Total != tc.cn01+tc.cn02 {
				t.Errorf("rows = %v, total = %d, want CN01 %d, CN02 %d and their sum", rows, list.Total, tc.cn01, tc.cn02)
			}
		})
	}
}

func TestTC0_12_BR472_DirectCallWithoutRightIsRefused(t *testing.T) {
	t.Parallel()
	may := newCafe()
	path := "/notes/" + addNote(t, may, may.cn01, "CN01").String()
	other := may.person(grant(may.whole, "orders.view", "orders.edit"))
	viewer := may.person(grant(may.cn01, "notes.view"))
	stranger := access.Actor{AccountID: uuid.New()}
	api := newClient(t, other, viewer)
	add := noteBody(t, "x", "0912346789", may.cn01)

	for _, tc := range []struct {
		name               string
		who                access.Actor
		method, path, body string
		want               *apierror.Error
	}{
		{"list without any right to notes", other, http.MethodGet, "/notes", "", apierror.NotFound},
		{"read without any right to notes", other, http.MethodGet, path, "", apierror.NotFound},
		{"add without any right to notes", other, http.MethodPost, "/notes", add, apierror.NotFound},
		{"add with the right to view", viewer, http.MethodPost, "/notes", add, apierror.NotAllowed},
		{"edit with the right to view", viewer, http.MethodPatch, path, `{"title":"x"}`, apierror.NotAllowed},
		{"list without a session", stranger, http.MethodGet, "/notes", "", apierror.SignedOut},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantError(t, api.call(t, tc.who, tc.method, tc.path, tc.body), tc.want)
		})
	}
	if unchanged := read[int](t, "SELECT count(*) FROM sample.notes WHERE organization_id = $1 AND title = 'CN01'", may.id); unchanged != 1 || countNotes(t, may) != 1 {
		t.Error("a refused request changed the records")
	}

	t.Run("a public route needs no session", func(t *testing.T) {
		handler, err := app.New(server.App, app.NobodySignedIn{})
		if err != nil {
			t.Fatal(err)
		}
		wantStatus(t, client{Handler: handler}.call(t, stranger, http.MethodGet, "/health", ""), http.StatusOK)
	})
}

func TestTC0_13_BR471_ViewHereAndEditThereDoNotCombine(t *testing.T) {
	t.Parallel()
	may := newCafe()
	here, there := addNote(t, may, may.cn01, "CN01"), addNote(t, may, may.cn02, "CN02")
	who := may.person(grant(may.cn01, "notes.view"), grant(may.cn02, "notes.view", "notes.edit"))
	api := newClient(t, who)

	wantStatus(t, api.call(t, who, http.MethodPatch, "/notes/"+there.String(), `{"title":"new"}`), http.StatusOK)
	w := api.call(t, who, http.MethodPatch, "/notes/"+here.String(), `{"title":"new"}`)
	if title := read[string](t, "SELECT title FROM sample.notes WHERE id = $1", here); title != "CN01" {
		t.Errorf("the record of CN01 was changed to %q", title)
	}
	wantError(t, w, apierror.NotAllowed)
}

func TestTC0_14_BR482_BR483_EditDoesNotIncludeApprove(t *testing.T) {
	t.Parallel()
	may := newCafe()
	note := addNote(t, may, may.cn01, "CN01")
	who := may.person(grant(may.cn01, "notes.view", "notes.edit"))

	w := newClient(t, who).call(t, who, http.MethodPost, "/notes/"+note.String()+"/approve", "")
	if read[bool](t, "SELECT approved FROM sample.notes WHERE id = $1", note) {
		t.Error("the record was approved")
	}
	wantError(t, w, apierror.NotAllowed)
}

func TestTC0_15_BR472_RevokedRightEndsAtTheNextRequest(t *testing.T) {
	t.Parallel()
	may := newCafe()
	path := "/notes/" + addNote(t, may, may.cn01, "CN01").String()
	who := may.person(grant(may.cn01, "notes.view", "notes.edit"))
	api := newClient(t, who)
	wantStatus(t, api.call(t, who, http.MethodPatch, path, `{"title":"first"}`), http.StatusOK)

	who.Grants = []access.Grant{grant(may.cn01, "notes.view")}
	api.actors.Set(who)
	t.Run("edit is revoked", func(t *testing.T) {
		wantError(t, api.call(t, who, http.MethodPatch, path, `{"title":"second"}`), apierror.NotAllowed)
	})
	who.Grants = nil
	api.actors.Set(who)
	t.Run("everything is revoked", func(t *testing.T) {
		wantError(t, api.call(t, who, http.MethodGet, path, ""), apierror.NotFound)
	})
}

func TestTC0_16_BR510_AnswerHoldsOnlyTheMaskedPhone(t *testing.T) {
	t.Parallel()
	const phone = "0912346789"
	may := newCafe()
	editor := may.person(grant(may.cn01, "notes.view", "notes.edit"))
	reader := may.person(grant(may.cn01, "notes.view", "notes.phone"))
	// The right to see phone numbers at CN02 must not open one of CN01.
	elsewhere := may.person(grant(may.cn01, "notes.view"), grant(may.cn02, "notes.view", "notes.phone"))
	api := newClient(t, editor, reader, elsewhere)
	added := api.call(t, editor, http.MethodPost, "/notes", noteBody(t, "Lan", phone, may.cn01))
	wantStatus(t, added, http.StatusCreated)
	path := "/notes/" + decode[struct{ ID uuid.UUID }](t, added).ID.String()

	for _, tc := range []struct {
		name               string
		who                access.Actor
		method, path, body string
		want, never        string
	}{
		{"record", editor, http.MethodGet, path, "", "******6789", phone},
		{"list", editor, http.MethodGet, "/notes", "", "******6789", phone},
		{"answer to a change", editor, http.MethodPatch, path, `{"title":"Lan"}`, "******6789", phone},
		{"right at another branch", elsewhere, http.MethodGet, path, "", "******6789", phone},
		{"with the right", reader, http.MethodGet, path, "", phone, "*"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := api.call(t, tc.who, tc.method, tc.path, tc.body)
			wantStatus(t, w, http.StatusOK)
			if body := w.Body.String(); !strings.Contains(body, `"`+tc.want+`"`) || strings.Contains(body, tc.never) {
				t.Errorf("answer = %s, want the phone as %s", body, tc.want)
			}
		})
	}
}

func TestTC0_29_BR636_FunctionOfStage2IsNotFound(t *testing.T) {
	t.Parallel()
	may := newCafe()
	owner := may.person(grant(may.whole, "warehouses.view", "warehouses.create", "notes.view"))
	api := newClient(t, owner)
	handler, err := app.New(server.App, api.actors)
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		for _, path := range []string{"/warehouses", "/supply-requests/" + uuid.NewString()} {
			t.Run(method+" "+path, func(t *testing.T) {
				wantError(t, client{Handler: handler}.call(t, owner, method, path, ""), apierror.NotFound)
			})
		}
	}
}
