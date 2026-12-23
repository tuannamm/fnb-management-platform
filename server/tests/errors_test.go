package tests

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fnb/server/internal/app"
	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/db"
	"fnb/server/tests/sample"
)

// newEngine builds the complete server with one route, GET /probe.
func newEngine(t *testing.T, operation string, register func(*gin.Engine)) (http.Handler, error) {
	t.Helper()
	spec, err := openapi3.NewLoader().LoadFromData([]byte(`
openapi: 3.0.3
info: { title: t, version: "1" }
paths:
  /probe:
    get: { ` + operation + ` responses: { default: { description: any } } }`))
	if err != nil {
		t.Fatal(err)
	}
	return app.NewEngine(spec, server.App, &sample.Actors{}, register)
}

func newProbe(t *testing.T, handler gin.HandlerFunc) http.Handler {
	t.Helper()
	engine, err := newEngine(t, "x-permission: public,", func(r *gin.Engine) { r.GET(app.Prefix+"/probe", handler) })
	if err != nil {
		t.Fatal(err)
	}
	return engine
}

func TestTC0_11_BR472_ServerDoesNotStartWithUndeclaredRoute(t *testing.T) {
	t.Parallel()
	nothing := func(*gin.Context) {}
	for _, tc := range []struct{ name, operation, method, path string }{
		{"route is not in the file", "x-permission: public,", http.MethodDelete, "/api/v1/secret"},
		{"route names no permission", "", http.MethodGet, "/probe"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newEngine(t, tc.operation, func(r *gin.Engine) {
				r.GET(app.Prefix+"/probe", nothing)
				r.DELETE(app.Prefix+"/secret", nothing)
			})
			if err == nil || !strings.Contains(err.Error(), tc.method) || !strings.Contains(err.Error(), tc.path) {
				t.Errorf("error = %v, want one that names %s %s", err, tc.method, tc.path)
			}
		})
	}
}

func TestTC0_23_BR515_HiddenAndMissingRecordsAreLoggedAlike(t *testing.T) {
	t.Parallel()
	may, la := newCafe(), newCafe()
	who := may.person(access.Grant{Role: "manager", Permissions: []access.Permission{"notes.view", "notes.edit"}, Scope: may.cn02})
	api := newClient(t, who)
	ids := []uuid.UUID{addNote(t, may, may.cn01, "CN01"), addNote(t, la, la.cn01, "Lá"), uuid.New()}
	var requests []string
	for _, id := range ids {
		w := api.call(t, who, http.MethodPatch, "/notes/"+id.String(), `{"title":"x"}`)
		wantError(t, w, apierror.NotFound)
		requests = append(requests, w.Header().Get("X-Request-Id"))
	}

	entries := logEntries(t, who)
	if len(entries) != len(ids) {
		t.Fatalf("%d log entries for 3 refusals (hidden, other organization, missing), want 3", len(entries))
	}
	for i, e := range entries {
		wantScope(t, e, may.cn02)
		if e.ObjectID.UUID != ids[i] || e.RequestID != requests[i] {
			t.Errorf("entry %d: object = %v, request = %s, want %s and %s", i, e.ObjectID, e.RequestID, ids[i], requests[i])
		}
		if e.Event != "request_refused" || e.Result != "refused" || e.Reason != "not_found" || e.Permission != "notes.edit" || e.ActorRole != "manager" {
			t.Errorf("entry %d = %+v, want request_refused, refused, not_found, notes.edit and manager", i, e)
		}
		e.ObjectID, e.RequestID = entries[0].ObjectID, entries[0].RequestID
		if e != entries[0] {
			t.Errorf("entry %d = %+v can be told apart from %+v", i, e, entries[0])
		}
	}
}

func TestTC0_23_BR515_RefusedRecordIsNamedWithTheScopes(t *testing.T) {
	t.Parallel()
	may := newCafe()
	who := may.person(grant(may.cn01, "notes.view"), grant(may.cn02, "notes.edit"))
	note := addNote(t, may, may.cn01, "CN01")
	wantError(t, newClient(t, who).call(t, who, http.MethodPatch, "/notes/"+note.String(), `{"title":"x"}`), apierror.NotAllowed)

	entries := logEntries(t, who)
	if len(entries) != 1 {
		t.Fatalf("%d log entries, want 1", len(entries))
	}
	if entries[0].ObjectID.UUID != note || entries[0].Reason != "not_allowed" {
		t.Errorf("object = %v, reason = %q, want %s and not_allowed", entries[0].ObjectID, entries[0].Reason, note)
	}
	wantScope(t, entries[0], may.cn01, may.cn02)
}

func TestTC0_23_BR515_RefusalIsLoggedWhenTheClientHasGone(t *testing.T) {
	t.Parallel()
	may := newCafe()
	who := may.person(grant(may.cn01, "notes.view"))
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	r := newRequest(t, who, http.MethodPost, "/notes", "{}", uuid.New()).WithContext(gone)
	newClient(t, who).ServeHTTP(httptest.NewRecorder(), r)
	if entries := logEntries(t, who); len(entries) != 1 {
		t.Errorf("%d log entries, want 1", len(entries))
	}
}

func TestTC0_23_BR515_RefusalAnswersWhileThePoolIsFull(t *testing.T) {
	t.Parallel()
	single, err := db.Open(t.Context(), server.AppURL+"&pool_max_conns=1")
	if err != nil {
		t.Fatal(err)
	}
	defer single.Close()
	may := newCafe()
	who := may.person(grant(may.cn01, "notes.view"))
	api := newClientOn(t, single, who)

	held, release, ended := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		ended <- single.InOrganization(t.Context(), may.id, func(pgx.Tx) error { close(held); <-release; return nil })
	}()
	select {
	case <-held:
	case err := <-ended:
		t.Fatal(err)
	}
	answered := make(chan *httptest.ResponseRecorder, 1)
	go func() { answered <- api.call(t, who, http.MethodPost, "/notes", "{}") }()

	select {
	case w := <-answered:
		close(release)
		wantError(t, w, apierror.NotAllowed)
	case <-time.After(6 * time.Second):
		t.Error("no answer after 6 seconds, the refusal waits for a free connection")
		close(release)
		<-answered
	}
	if err := <-ended; err != nil {
		t.Error(err)
	}
}

// captureOutput collects everything that the server prints, through slog, gin or the standard streams.
// A test that calls it must not be parallel, because these are shared by the whole program.
func captureOutput(t *testing.T) (printed func() string) {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr, ginOut, ginErr := os.Stdout, os.Stderr, gin.DefaultWriter, gin.DefaultErrorWriter
	logger, logOut, logFlags := slog.Default(), log.Writer(), log.Flags()
	os.Stdout, os.Stderr, gin.DefaultWriter, gin.DefaultErrorWriter = file, file, file, file
	slog.SetDefault(slog.New(slog.NewTextHandler(file, nil)))
	t.Cleanup(func() {
		os.Stdout, os.Stderr, gin.DefaultWriter, gin.DefaultErrorWriter = stdout, stderr, ginOut, ginErr
		slog.SetDefault(logger)
		log.SetOutput(logOut)
		log.SetFlags(logFlags)
		file.Close()
	})
	return func() string {
		text, err := os.ReadFile(file.Name())
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
}

func TestTC0_23_SRS0_5_SystemErrorHidesSentValues(t *testing.T) {
	printed := captureOutput(t)
	const sent = "bi-mat-7731"
	probe := newProbe(t, func(c *gin.Context) {
		apierror.Write(c, server.App.InOrganization(c, uuid.New(), func(tx pgx.Tx) error {
			_, err := tx.Exec(c, "SELECT $1::text::uuid", c.Query("q"))
			if err == nil || !strings.Contains(err.Error(), sent) {
				t.Errorf("PostgreSQL answered %v, want an error that repeats the value, otherwise the test proves nothing", err)
			}
			return err
		}))
	})
	w := httptest.NewRecorder()
	probe.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/probe?q="+sent, nil))

	wantError(t, w, apierror.System)
	id := w.Header().Get("X-Request-Id")
	want, err := json.Marshal(map[string]string{"code": "system_error", "message": apierror.System.Message, "request_id": id})
	if err != nil {
		t.Fatal(err)
	}
	if w.Body.String() != string(want) {
		t.Errorf("answer = %s, want only %s", w.Body, want)
	}
	text := printed()
	if !strings.Contains(text, id) || !strings.Contains(text, "22P02") {
		t.Errorf("server log = %q, want the request %s and SQLSTATE 22P02", text, id)
	}
	if strings.Contains(text, sent) {
		t.Errorf("server log = %q holds the sent value", text)
	}
}

func panicsForTheTest(cause any) { panic(cause) }

func TestTC0_23_SRS0_5_PanicIsLoggedOnceWithoutTheRequest(t *testing.T) {
	const cause = "broken-invariant-4821"
	for name, tc := range map[string]struct {
		cause any
		full  bool
	}{
		"any cause": {errors.New(cause), true},
		// gin treats a lost connection apart and prints the request headers.
		"lost connection": {&os.SyscallError{Syscall: "write", Err: syscall.EPIPE}, false},
	} {
		t.Run(name, func(t *testing.T) {
			printed := captureOutput(t)
			probe := newProbe(t, func(*gin.Context) { panicsForTheTest(tc.cause) })
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/probe?q=query-7731", nil)
			r.Header.Set("Cookie", "session=cookie-7731")
			w := httptest.NewRecorder()
			probe.ServeHTTP(w, r)

			text := printed()
			for _, secret := range []string{"cookie-7731", "query-7731"} {
				if strings.Contains(text, secret) {
					t.Errorf("the output holds %s:\n%s", secret, text)
				}
			}
			if !tc.full {
				return
			}
			wantError(t, w, apierror.System)
			if n := strings.Count(text, cause); n != 1 {
				t.Errorf("the panic is logged %d times, want once", n)
			}
			if !strings.Contains(text, w.Header().Get("X-Request-Id")) {
				t.Errorf("the output does not hold the request %s", w.Header().Get("X-Request-Id"))
			}
			logged := ""
			for line := range strings.Lines(text) {
				if strings.Contains(line, w.Header().Get("X-Request-Id")) {
					logged += line
				}
			}
			if !strings.Contains(logged, "panicsForTheTest") {
				t.Errorf("the log line with the request id holds no stack: %s", logged)
			}
		})
	}
}

func TestTC0_23_SRS0_5_PanicWithADatabaseErrorHidesSentValues(t *testing.T) {
	printed := captureOutput(t)
	probe := newProbe(t, func(*gin.Context) {
		panicsForTheTest(&pgconn.PgError{Code: "22P02", Message: `invalid input syntax for type uuid: "bi-mat-7731"`})
	})
	w := httptest.NewRecorder()
	probe.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/probe", nil))

	wantError(t, w, apierror.System)
	if text := printed(); strings.Contains(text, "bi-mat-7731") || !strings.Contains(text, "22P02") {
		t.Errorf("server log = %q, want SQLSTATE 22P02 without the sent value", text)
	}
}

func TestTC0_23_SRS0_5_PanicAfterTheAnswerStartedAddsNothing(t *testing.T) {
	captureOutput(t)
	probe := newProbe(t, func(c *gin.Context) {
		c.String(http.StatusOK, "started")
		panicsForTheTest("late")
	})
	w := httptest.NewRecorder()
	probe.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/probe", nil))
	if w.Body.String() != "started" {
		t.Errorf("answer = %q, want only the part that was already written", w.Body)
	}
}
