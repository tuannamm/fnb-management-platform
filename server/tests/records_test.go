package tests

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/actionid"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/audit"
	"fnb/server/tests/sample"
)

func TestTC0_17_BR427_ExportHoldsNoReadableValue(t *testing.T) {
	t.Parallel()
	may := newCafe()
	who := may.person(grant(may.cn01, "notes.view", "notes.edit"))
	api := newClient(t, who)
	mark := strings.ReplaceAll(uuid.NewString(), "-", "")
	// The sample module has one personal field, so each kind of value goes through it.
	values := map[string]string{"name": "Nguyễn Thị Lan " + mark, "phone": "+84" + mark, "email": mark + "@example.com"}
	for kind, value := range values {
		wantStatus(t, api.call(t, who, http.MethodPost, "/notes", noteBody(t, "title-"+mark+"-"+kind, value, may.cn01)), http.StatusCreated)
	}

	dump, err := server.Dump(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(dump)
	for kind, value := range values {
		if !strings.Contains(dump, "title-"+mark+"-"+kind) {
			t.Fatalf("the export does not hold the record with the %s, the test proves nothing", kind)
		}
		for form, text := range map[string]string{
			"plain text": strings.ToLower(value),
			"hex":        hex.EncodeToString([]byte(value)),
		} {
			if strings.Contains(lower, text) {
				t.Errorf("the export holds the %s as %s", kind, form)
			}
		}
		if strings.Contains(dump, base64.RawStdEncoding.EncodeToString([]byte(value))) || strings.Contains(dump, base64.RawURLEncoding.EncodeToString([]byte(value))) {
			t.Errorf("the export holds the %s as base64", kind)
		}
	}
}

func TestTC0_21_BR614_LogEntryCannotChange(t *testing.T) {
	t.Parallel()
	for name, sql := range map[string]string{
		"change": "UPDATE core.log_entries SET reason = 'changed' WHERE id = $1",
		"delete": "DELETE FROM core.log_entries WHERE id = $1",
	} {
		t.Run(name, func(t *testing.T) {
			may, id := newCafe(), uuid.New()
			exec(t, "INSERT INTO core.log_entries (id, organization_id, event, result) VALUES ($1, $2, 'record_changed', 'allowed')", id, may.id)
			_, err := inOrganization(t, may, sql, id)
			wantRefused(t, err, "42501", "permission denied")
			if same := read[int](t, "SELECT count(*) FROM core.log_entries WHERE id = $1 AND reason = ''", id); same != 1 {
				t.Error("the log entry is no longer the same")
			}
		})
	}
	t.Run("empty the table", func(t *testing.T) {
		// Asking for the right instead of running TRUNCATE keeps the entries of the other tests.
		if read[bool](t, "SELECT has_table_privilege('fnb_app', 'core.log_entries', 'TRUNCATE')") {
			t.Error("fnb_app may empty core.log_entries")
		}
	})
}

func TestTC0_22_BR615_ChangeAndLogEntryAreSavedTogether(t *testing.T) {
	t.Parallel()
	add := func(t *testing.T, c cafe, who access.Actor, event audit.Event) error {
		return server.App.InOrganization(t.Context(), c.id, func(tx pgx.Tx) error {
			_, err := sample.AddNote(t.Context(), tx, keyring(t), who, "Giá", "0912346789", c.cn01, event)
			return err
		})
	}
	t.Run("both are saved", func(t *testing.T) {
		may := newCafe()
		who := may.person()
		if err := add(t, may, who, audit.RecordChanged); err != nil {
			t.Fatal(err)
		}
		entries := read[int](t, `SELECT count(*) FROM core.log_entries l JOIN sample.notes n ON n.id = l.object_id
			WHERE l.organization_id = $1 AND l.actor_account_id = $2 AND l.event = 'record_changed' AND l.object_type = 'note' AND l.result = 'allowed'`, may.id, who.AccountID)
		if entries != 1 || countNotes(t, may) != 1 {
			t.Errorf("%d notes and %d log entries about them, want 1 and 1", countNotes(t, may), entries)
		}
	})
	t.Run("the log entry fails", func(t *testing.T) {
		may := newCafe()
		if err := add(t, may, may.person(), "unknown_event"); err == nil {
			t.Error("the unknown event was accepted")
		}
		if notes := countNotes(t, may); notes != 0 {
			t.Errorf("%d notes were saved without a log entry, want 0", notes)
		}
	})
}

func TestTC0_23_BR515_RefusalIsLoggedWithoutSentValues(t *testing.T) {
	t.Parallel()
	const title, phone = "Bí mật 7731", "0912346789"
	for _, tc := range []struct {
		name   string
		grants func(cafe) []access.Grant
		want   *apierror.Error
	}{
		{"no right to the route", func(c cafe) []access.Grant {
			return []access.Grant{{Role: "warehouse_staff", Permissions: []access.Permission{"stock.view"}, Scope: c.cn01}, {Role: "hr", Permissions: []access.Permission{"employees.view"}, Scope: c.cn02}}
		}, apierror.NotFound},
		{"right to view only", func(c cafe) []access.Grant {
			return []access.Grant{{Role: "warehouse_staff", Permissions: []access.Permission{"notes.view"}, Scope: c.cn01}, {Role: "hr", Permissions: []access.Permission{"employees.view"}, Scope: c.cn02}}
		}, apierror.NotAllowed},
		{"right to edit at another branch", func(c cafe) []access.Grant {
			return []access.Grant{{Role: "warehouse_staff", Permissions: []access.Permission{"notes.view"}, Scope: c.cn01}, {Role: "hr", Permissions: []access.Permission{"notes.edit"}, Scope: c.cn02}}
		}, apierror.NotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			may := newCafe()
			who := may.person(tc.grants(may)...)
			note := addNote(t, may, may.cn01, "CN01")
			w := newClient(t, who).call(t, who, http.MethodPatch, "/notes/"+note.String()+"?q=7731", noteBody(t, title, phone, may.cn01))

			rows, err := server.Owner.Query(t.Context(), `SELECT organization_id, event, result, actor_role, reason, request_id, to_jsonb(l)::text AS text FROM core.log_entries l WHERE actor_account_id = $1`, who.AccountID)
			if err != nil {
				t.Fatal(err)
			}
			entries, err := pgx.CollectRows(rows, pgx.RowToStructByName[struct {
				OrganizationID                                    uuid.UUID
				Event, Result, ActorRole, Reason, RequestID, Text string
			}])
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 {
				t.Errorf("%d log entries about the refusal, want 1", len(entries))
			}
			wantError(t, w, tc.want)
			if t.Failed() {
				return
			}
			e := entries[0]
			if e.OrganizationID != may.id || e.Event != "request_refused" || e.Result != "refused" || e.Reason == "" || e.RequestID != w.Header().Get("X-Request-Id") {
				t.Errorf("entry = %s, want request_refused, refused, a reason, organization %s and request %s", e.Text, may.id, w.Header().Get("X-Request-Id"))
			}
			if !strings.Contains(e.ActorRole, "warehouse_staff") || !strings.Contains(e.ActorRole, "hr") {
				t.Errorf("actor_role = %q, want both roles", e.ActorRole)
			}
			if !strings.Contains(e.Text, "notes.edit") {
				t.Errorf("entry = %s, want the permission notes.edit", e.Text)
			}
			for _, sent := range []string{"Bí mật", phone, "q=7731"} {
				if strings.Contains(e.Text, sent) {
					t.Errorf("entry = %s holds the sent value %q", e.Text, sent)
				}
			}
		})
	}
}

func TestTC0_24_BR462_RepeatReturnsTheFirstResult(t *testing.T) {
	t.Parallel()
	may, la := newCafe(), newCafe()
	who, other := may.person(grant(may.cn01, "notes.edit")), la.person(grant(la.cn01, "notes.edit"))
	api := newClient(t, who, other)
	body, action := noteBody(t, "10 kg cà phê", "0912346789", may.cn01), uuid.New()

	first := api.submit(t, who, http.MethodPost, "/notes", body, action)
	wantStatus(t, first, http.StatusCreated)
	again := api.submit(t, who, http.MethodPost, "/notes", body, action)
	wantStatus(t, again, http.StatusCreated)
	if a, b := decode[map[string]any](t, first), decode[map[string]any](t, again); !reflect.DeepEqual(a, b) {
		t.Errorf("second answer = %v, want the first %v", b, a)
	}
	if notes := countNotes(t, may); notes != 1 {
		t.Errorf("%d records exist, want 1", notes)
	}

	// The identifier is unique only within one organization.
	wantStatus(t, api.submit(t, other, http.MethodPost, "/notes", noteBody(t, "10 kg cà phê", "0912346789", la.cn01), action), http.StatusCreated)
	if notes := countNotes(t, la); notes != 1 {
		t.Errorf("%d records exist in the other organization, want 1", notes)
	}
}

func TestTC0_25_BR462_SameIdentifierWithOtherContentIsRefused(t *testing.T) {
	t.Parallel()
	may := newCafe()
	who := may.person(grant(may.cn01, "notes.edit"))
	api, action := newClient(t, who), uuid.New()
	wantStatus(t, api.submit(t, who, http.MethodPost, "/notes", noteBody(t, "10 kg", "0912346789", may.cn01), action), http.StatusCreated)

	w := api.submit(t, who, http.MethodPost, "/notes", noteBody(t, "20 kg", "0912346789", may.cn01), action)
	if notes := countNotes(t, may); notes != 1 {
		t.Errorf("%d records exist, want 1", notes)
	}
	wantError(t, w, apierror.RepeatedID)
}

func TestTC0_26_BR462_SameIdentifierAtTheSameMoment(t *testing.T) {
	t.Parallel()
	stop := errors.New("stop")
	for _, tc := range []struct {
		name     string
		firstErr error
		calls    int
	}{
		{"the first is saved", nil, 0},
		{"the first is undone", stop, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			may, keys := newCafe(), keyring(t)
			who := may.person()
			action := actionid.Action{ID: uuid.New(), OrganizationID: may.id, AccountID: who.AccountID, Operation: "POST /api/v1/notes", Content: []byte("same content")}
			run := func(fn func(tx pgx.Tx, r actionid.Result) error) (result actionid.Result, err error) {
				err = server.App.InOrganization(ctx, may.id, func(tx pgx.Tx) (err error) {
					result, err = actionid.Run(ctx, tx, action, func() (actionid.Result, error) {
						r, err := sample.AddNote(ctx, tx, keys, who, "Cà phê", "0912346789", may.cn01, audit.RecordChanged)
						if err != nil {
							return r, err
						}
						return r, fn(tx, r)
					})
					return err
				})
				return result, err
			}

			working, secondDone := make(chan struct{}), make(chan struct{})
			var first, second actionid.Result
			var firstErr, secondErr error
			var secondCalls int
			var wg sync.WaitGroup
			wg.Go(func() {
				first, firstErr = run(func(tx pgx.Tx, _ actionid.Result) error {
					close(working)
					if err := waitUntilBlocked(ctx, tx, secondDone); err != nil {
						return err
					}
					return tc.firstErr
				})
			})
			wg.Go(func() {
				defer close(secondDone)
				select {
				case <-working:
				case <-ctx.Done():
					return
				}
				second, secondErr = run(func(pgx.Tx, actionid.Result) error { secondCalls++; return nil })
			})
			wg.Wait()

			if !errors.Is(firstErr, tc.firstErr) || secondErr != nil {
				t.Fatalf("errors = %v and %v, want %v and none", firstErr, secondErr, tc.firstErr)
			}
			if secondCalls != tc.calls {
				t.Errorf("the second request did the work %d times, want %d", secondCalls, tc.calls)
			}
			if notes := countNotes(t, may); notes != 1 {
				t.Errorf("%d records exist, want 1", notes)
			}
			if tc.firstErr == nil && first != second {
				t.Errorf("results = %v and %v, want the same", first, second)
			}
		})
	}
}

// waitUntilBlocked returns when another transaction waits for tx, or when the other request has ended without waiting.
func waitUntilBlocked(ctx context.Context, tx pgx.Tx, otherDone <-chan struct{}) error {
	var pid int
	if err := tx.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&pid); err != nil {
		return err
	}
	for {
		var blocked bool
		if err := server.Owner.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE $1 = ANY (pg_blocking_pids(pid)))", pid).Scan(&blocked); err != nil || blocked {
			return err
		}
		select {
		case <-otherDone:
			return nil
		default:
		}
	}
}

func TestTC0_17_BR427_ActionResultsHoldNoAnswer(t *testing.T) {
	t.Parallel()
	const phone = "0912346789"
	may := newCafe()
	who := may.person(grant(may.cn01, "notes.view", "notes.edit"))
	wantStatus(t, newClient(t, who).call(t, who, http.MethodPost, "/notes", noteBody(t, "Lan", phone, may.cn01)), http.StatusCreated)
	row := read[string](t, "SELECT to_jsonb(a)::text FROM core.action_results a WHERE scope_id = $1", may.id)
	if strings.Contains(row, phone) || strings.Contains(row, hex.EncodeToString([]byte(phone))) {
		t.Errorf("action result = %s holds the phone", row)
	}

	columns := read[[]string](t, `SELECT COALESCE(array_agg(attname || ' ' || format_type(atttypid, NULL)), '{}') FROM pg_attribute
		WHERE attrelid = 'core.action_results'::regclass AND attnum > 0 AND NOT attisdropped
		  AND atttypid::regtype::text IN ('json', 'jsonb', 'text', 'character varying', 'character', 'xml')`)
	if len(columns) != 0 {
		t.Errorf("columns %v could hold an answer", columns)
	}
}

func TestTC0_21_BR614_CatalogExactRightsOfTheApplication(t *testing.T) {
	t.Parallel()
	// rights lists the columns for which fnb_app holds the privilege, also when it comes from the whole table.
	rights := func(t *testing.T, table, privilege string) []string {
		return read[[]string](t, `SELECT COALESCE(array_agg(attname::text ORDER BY attnum), '{}') FROM pg_attribute
			WHERE attrelid = $1::regclass AND attnum > 0 AND NOT attisdropped AND has_column_privilege('fnb_app', attrelid, attnum, $2)`, table, privilege)
	}
	all := func(t *testing.T, table string) []string {
		return read[[]string](t, "SELECT array_agg(attname::text ORDER BY attnum) FROM pg_attribute WHERE attrelid = $1::regclass AND attnum > 0 AND NOT attisdropped", table)
	}
	for table, want := range map[string]struct {
		notInsert string
		update    []string
	}{
		"core.log_entries":    {"at", nil},
		"core.action_results": {"created_at", []string{"status", "record_id"}},
	} {
		t.Run(table, func(t *testing.T) {
			columns := all(t, table)
			if got := rights(t, table, "SELECT"); !slices.Equal(got, columns) {
				t.Errorf("may read %v, want every column %v", got, columns)
			}
			insert := rights(t, table, "INSERT")
			if len(insert) == 0 || slices.Contains(insert, want.notInsert) {
				t.Errorf("may insert %v, want some columns without %s", insert, want.notInsert)
			}
			if got := rights(t, table, "UPDATE"); !slices.Equal(got, want.update) {
				t.Errorf("may update %v, want %v", got, want.update)
			}
			for _, privilege := range []string{"DELETE", "TRUNCATE", "TRIGGER", "REFERENCES", "MAINTAIN"} {
				if read[bool](t, "SELECT has_table_privilege('fnb_app', $1, $2)", table, privilege) {
					t.Errorf("holds %s", privilege)
				}
			}
		})
	}
	t.Run("core.isolate", func(t *testing.T) {
		if read[bool](t, "SELECT has_function_privilege('fnb_app', 'core.isolate(regclass, text)', 'EXECUTE')") {
			t.Error("fnb_app may run core.isolate")
		}
	})
}

func TestTC0_22_BR515_BR615_EveryChangeWritesOneFullEntry(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ method, path, permission string }{
		"add":     {http.MethodPost, "/notes", "notes.edit"},
		"edit":    {http.MethodPatch, "/notes/:id", "notes.edit"},
		"approve": {http.MethodPost, "/notes/:id/approve", "notes.approve"},
	} {
		t.Run(name, func(t *testing.T) {
			may := newCafe()
			who := may.person(access.Grant{Role: "product_manager", Permissions: []access.Permission{"notes.view", "notes.edit", "notes.approve"}, Scope: may.cn01})
			api, action := newClient(t, who), uuid.New()
			path := strings.Replace(tc.path, ":id", addNote(t, may, may.cn01, "CN01").String(), 1)
			body := noteBody(t, "Cà phê", "0912346789", may.cn01)

			first := api.submit(t, who, tc.method, path, body, action)
			if first.Code != http.StatusOK && first.Code != http.StatusCreated {
				t.Fatalf("answer = %d %s", first.Code, first.Body)
			}
			wantStatus(t, api.submit(t, who, tc.method, path, body, action), first.Code)

			entries := logEntries(t, who)
			if len(entries) != 1 {
				t.Fatalf("%d log entries after the change and its repeat, want 1", len(entries))
			}
			e := entries[0]
			if e.Result != "allowed" || e.ActorRole != "product_manager" || e.Permission != tc.permission || e.RequestID != first.Header().Get("X-Request-Id") {
				t.Errorf("entry = %+v, want allowed, product_manager, %s and request %s", e, tc.permission, first.Header().Get("X-Request-Id"))
			}
			if id := decode[struct{ ID uuid.UUID }](t, first).ID; e.ObjectID.UUID != id {
				t.Errorf("object = %v, want %s", e.ObjectID, id)
			}
			wantScope(t, e, may.cn01)
		})
	}
}

func TestTC0_24_BR462_RepeatedEditDoesNotUndoALaterOne(t *testing.T) {
	t.Parallel()
	may := newCafe()
	who := may.person(grant(may.cn01, "notes.view", "notes.edit"))
	api, action := newClient(t, who), uuid.New()
	note := addNote(t, may, may.cn01, "old")
	path := "/notes/" + note.String()

	wantStatus(t, api.submit(t, who, http.MethodPatch, path, `{"title":"first"}`, action), http.StatusOK)
	wantStatus(t, api.call(t, who, http.MethodPatch, path, `{"title":"second"}`), http.StatusOK)
	wantStatus(t, api.submit(t, who, http.MethodPatch, path, `{"title":"first"}`, action), http.StatusOK)
	if title := read[string](t, "SELECT title FROM sample.notes WHERE id = $1", note); title != "second" {
		t.Errorf("title = %q after the repeat, want second", title)
	}
}

func TestTC0_24_BR462_ChangeWithoutIdentifierIsRefused(t *testing.T) {
	t.Parallel()
	may := newCafe()
	who := may.person(grant(may.cn01, "notes.view", "notes.edit", "notes.approve"))
	api := newClient(t, who)
	note := addNote(t, may, may.cn01, "CN01")
	path := "/notes/" + note.String()
	for name, r := range map[string]struct{ method, path string }{
		"add": {http.MethodPost, "/notes"}, "edit": {http.MethodPatch, path}, "approve": {http.MethodPost, path + "/approve"},
	} {
		t.Run(name, func(t *testing.T) {
			wantError(t, api.submit(t, who, r.method, r.path, noteBody(t, "x", "0912346789", may.cn01), uuid.Nil), apierror.InvalidInput)
		})
	}
	if same := read[int](t, "SELECT count(*) FROM sample.notes WHERE organization_id = $1 AND title = 'CN01' AND NOT approved", may.id); same != 1 || countNotes(t, may) != 1 {
		t.Error("a request without an identifier changed the records")
	}
}

func TestTC0_24_BR462_BR472_RepeatFollowsTheCurrentRights(t *testing.T) {
	t.Parallel()
	const phone = "0912346789"
	may := newCafe()
	for _, tc := range []struct {
		name string
		now  []access.Grant
		want *apierror.Error
	}{
		{"every right is revoked", nil, apierror.NotFound},
		{"edit is revoked", []access.Grant{grant(may.cn01, "notes.view")}, apierror.NotAllowed},
		{"edit is moved to another branch", []access.Grant{grant(may.cn02, "notes.view", "notes.edit")}, apierror.NotFound},
		{"the right to see phone numbers is revoked", []access.Grant{grant(may.cn01, "notes.view", "notes.edit")}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			who := may.person(grant(may.cn01, "notes.view", "notes.edit", "notes.phone"))
			api, action, body := newClient(t, who), uuid.New(), noteBody(t, "Lan", phone, may.cn01)
			first := api.submit(t, who, http.MethodPost, "/notes", body, action)
			wantStatus(t, first, http.StatusCreated)
			if !strings.Contains(first.Body.String(), phone) {
				t.Fatalf("first answer = %s, want the phone, otherwise the test proves nothing", first.Body)
			}

			who.Grants = tc.now
			api.actors.Set(who)
			again := api.submit(t, who, http.MethodPost, "/notes", body, action)
			if text := again.Body.String(); strings.Contains(text, phone) || tc.want != nil && strings.Contains(text, "Lan") {
				t.Errorf("answer to the repeat = %s shows hidden values", text)
			}
			if tc.want != nil {
				wantError(t, again, tc.want)
				return
			}
			wantStatus(t, again, http.StatusCreated)
			if !strings.Contains(again.Body.String(), "******6789") {
				t.Errorf("answer to the repeat = %s, want the masked phone", again.Body)
			}
		})
	}
}

func TestTC0_25_BR462_SameIdentifierFromAnotherPersonIsRefused(t *testing.T) {
	t.Parallel()
	may := newCafe()
	lan, nam := may.person(grant(may.cn01, "notes.view", "notes.edit")), may.person(grant(may.cn01, "notes.view", "notes.edit"))
	api, action, body := newClient(t, lan, nam), uuid.New(), noteBody(t, "10 kg", "0912346789", may.cn01)
	wantStatus(t, api.submit(t, lan, http.MethodPost, "/notes", body, action), http.StatusCreated)

	w := api.submit(t, nam, http.MethodPost, "/notes", body, action)
	if notes := countNotes(t, may); notes != 1 {
		t.Errorf("%d records exist, want 1", notes)
	}
	wantError(t, w, apierror.RepeatedID)
}

func TestTC0_25_BR462_SameIdentifierForAnotherOperationIsRefused(t *testing.T) {
	t.Parallel()
	may := newCafe()
	action := actionid.Action{ID: uuid.New(), OrganizationID: may.id, AccountID: uuid.New(), Operation: "POST /api/v1/notes/1/approve", Content: []byte("{}")}
	calls := 0
	run := func() error {
		return server.App.InOrganization(t.Context(), may.id, func(tx pgx.Tx) error {
			_, err := actionid.Run(t.Context(), tx, action, func() (actionid.Result, error) {
				calls++
				return actionid.Result{Status: http.StatusOK, RecordID: uuid.New()}, nil
			})
			return err
		})
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	action.Operation = "POST /api/v1/notes/2/approve"
	if err := run(); !errors.Is(err, apierror.RepeatedID) || calls != 1 {
		t.Errorf("error = %v after %d calls of the work, want repeated_id after 1", err, calls)
	}
}
