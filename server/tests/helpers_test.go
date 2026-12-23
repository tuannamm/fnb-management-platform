package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/crypto"
	"fnb/server/tests/sample"
)

// cafe is a new organization with two branches.
type cafe struct {
	id         uuid.UUID
	whole      access.Unit
	cn01, cn02 access.Unit
}

func newCafe() cafe {
	id := uuid.New()
	return cafe{id, access.Unit{Kind: access.Organization, ID: id}, access.Unit{Kind: access.Branch, ID: uuid.New()}, access.Unit{Kind: access.Branch, ID: uuid.New()}}
}

func grant(scope access.Unit, permissions ...access.Permission) access.Grant {
	return access.Grant{Role: "role", Permissions: permissions, Scope: scope}
}

func (c cafe) person(grants ...access.Grant) access.Actor {
	return access.Actor{AccountID: uuid.New(), OrganizationID: c.id, Grants: grants}
}

func keyring(t *testing.T) *crypto.Keyring {
	t.Helper()
	keys, err := crypto.NewKeyring(map[byte][]byte{1: bytes.Repeat([]byte{1}, 32)}, 1, bytes.Repeat([]byte{2}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return keys
}

// exec prepares data as the owner, past every protection.
func exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := server.Owner.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// read checks data as the owner.
func read[T any](t *testing.T, sql string, args ...any) (value T) {
	t.Helper()
	if err := server.Owner.QueryRow(t.Context(), sql, args...).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func addNote(t *testing.T, c cafe, unit access.Unit, title string) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	exec(t, "INSERT INTO sample.notes (id, organization_id, unit_kind, unit_id, title, created_by) VALUES ($1, $2, $3, $4, $5, $6)", id, c.id, unit.Kind, unit.ID, title, uuid.New())
	return id
}

func countNotes(t *testing.T, c cafe) int {
	t.Helper()
	return read[int](t, "SELECT count(*) FROM sample.notes WHERE organization_id = $1", c.id)
}

// inOrganization runs one statement as the application account and returns the number of rows and the error.
func inOrganization(t *testing.T, c cafe, sql string, args ...any) (int64, error) {
	t.Helper()
	var tag pgconn.CommandTag
	err := server.App.InOrganization(t.Context(), c.id, func(tx pgx.Tx) (err error) {
		tag, err = tx.Exec(t.Context(), sql, args...)
		return err
	})
	return tag.RowsAffected(), err
}

// wantRefused checks the SQLSTATE and the words that tell why the database refused.
func wantRefused(t *testing.T, err error, state, words string) {
	t.Helper()
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != state || !strings.Contains(pg.Message, words) {
		t.Errorf("database error = %v, want SQLSTATE %s with %q", err, state, words)
	}
}

// client calls the complete server with the sample module.
type client struct {
	http.Handler
	actors *sample.Actors
}

func newClient(t *testing.T, people ...access.Actor) client {
	t.Helper()
	actors := &sample.Actors{}
	for _, p := range people {
		actors.Set(p)
	}
	handler, err := sample.New(server.App, keyring(t), actors)
	if err != nil {
		t.Fatal(err)
	}
	return client{handler, actors}
}

func (c client) call(t *testing.T, who access.Actor, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return c.submit(t, who, method, path, body, uuid.New())
}

func (c client) submit(t *testing.T, who access.Actor, method, path, body string, action uuid.UUID) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, "/api/v1"+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Account", who.AccountID.String())
	r.Header.Set("X-Action-Id", action.String())
	w := httptest.NewRecorder()
	c.ServeHTTP(w, r)
	return w
}

func noteBody(t *testing.T, title, phone string, unit access.Unit) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{"title": title, "phone": phone, "unit_kind": unit.Kind, "unit_id": unit.ID})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func wantStatus(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("answer = %d %s, want %d", w.Code, w.Body, status)
	}
}

func wantError(t *testing.T, w *httptest.ResponseRecorder, want *apierror.Error) {
	t.Helper()
	var got struct {
		Code      string
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("answer = %d %q, want %d %s", w.Code, w.Body, want.Status, want.Code)
	}
	if w.Code != want.Status || got.Code != want.Code {
		t.Fatalf("answer = %d %s, want %d %s", w.Code, w.Body, want.Status, want.Code)
	}
	if got.RequestID == "" || got.RequestID != w.Header().Get("X-Request-Id") {
		t.Errorf("request_id = %q, want the value of X-Request-Id %q", got.RequestID, w.Header().Get("X-Request-Id"))
	}
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) (value T) {
	t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), &value); err != nil {
		t.Fatalf("answer %q: %v", w.Body, err)
	}
	return value
}
