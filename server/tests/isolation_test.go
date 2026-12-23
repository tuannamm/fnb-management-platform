package tests

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/db"
)

func visibleNotes(t *testing.T, database *db.DB, c cafe) (ids []uuid.UUID, connection int) {
	t.Helper()
	err := database.InOrganization(t.Context(), c.id, func(tx pgx.Tx) error {
		if err := tx.QueryRow(t.Context(), "SELECT pg_backend_pid()").Scan(&connection); err != nil {
			return err
		}
		rows, err := tx.Query(t.Context(), "SELECT id FROM sample.notes")
		if err != nil {
			return err
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return ids, connection
}

func TestTC0_01_BR04_BR521_OnlyOwnRecordsReturn(t *testing.T) {
	t.Parallel()
	may, la := newCafe(), newCafe()
	mayNote, laNote := addNote(t, may, may.cn01, "Mây"), addNote(t, la, la.cn01, "Lá")

	if ids, _ := visibleNotes(t, server.App, may); !slices.Equal(ids, []uuid.UUID{mayNote}) {
		t.Errorf("Mây Coffee sees %d records (that of Lá Tea: %v), want only its own", len(ids), slices.Contains(ids, laNote))
	}
}

// seedEveryTable puts one row of c into every business table that exists in the tests.
func seedEveryTable(t *testing.T, c cafe) (note uuid.UUID) {
	t.Helper()
	note = addNote(t, c, c.cn01, "seed")
	exec(t, "INSERT INTO sample.comments (id, organization_id, note_id) VALUES ($1, $2, $3)", uuid.New(), c.id, note)
	exec(t, "INSERT INTO core.log_entries (id, organization_id, event, result) VALUES ($1, $2, 'record_changed', 'allowed')", uuid.New(), c.id)
	exec(t, "INSERT INTO core.action_results (scope_id, action_id, content_hash) VALUES ($1, $2, '\\x00')", c.id, uuid.New())
	return note
}

var businessTables = map[string]string{"sample.notes": "organization_id", "sample.comments": "organization_id", "core.log_entries": "organization_id", "core.action_results": "scope_id"}

func TestTC0_02_BR04_NothingReturnsWithoutOrganization(t *testing.T) {
	t.Parallel()
	seedEveryTable(t, newCafe())
	conn, err := pgx.Connect(t.Context(), server.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(t.Context())
	for table := range businessTables {
		t.Run(table, func(t *testing.T) {
			var rows int
			if err := conn.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&rows); err != nil || rows != 0 {
				t.Errorf("%d rows return (error %v), want 0", rows, err)
			}
		})
	}
	t.Run("transaction with an empty organization", func(t *testing.T) {
		ran := false
		err := server.App.InOrganization(t.Context(), uuid.Nil, func(pgx.Tx) error { ran = true; return nil })
		if !errors.Is(err, db.ErrNoOrganization) || ran {
			t.Errorf("error = %v and the work ran: %v, want ErrNoOrganization before any work", err, ran)
		}
	})
}

func TestTC0_03_BR04_RecordOfAnotherOrganizationCannotChange(t *testing.T) {
	t.Parallel()
	may, la := newCafe(), newCafe()
	for name, sql := range map[string]string{
		"change": "UPDATE sample.notes SET title = 'taken' WHERE id = $1",
		"delete": "DELETE FROM sample.notes WHERE id = $1",
	} {
		t.Run(name, func(t *testing.T) {
			note := addNote(t, la, la.cn01, "Lá")
			if rows, err := inOrganization(t, may, sql, note); err != nil || rows != 0 {
				t.Errorf("%d rows changed (error %v), want 0", rows, err)
			}
			if left := read[int](t, "SELECT count(*) FROM sample.notes WHERE id = $1 AND title = 'Lá'", note); left != 1 {
				t.Error("the record of Lá Tea is no longer the same")
			}
		})
	}
}

func TestTC0_04_BR04_RowForAnotherOrganizationIsRefused(t *testing.T) {
	t.Parallel()
	may, la := newCafe(), newCafe()
	const refused = "row-level security"

	t.Run("add a note", func(t *testing.T) {
		_, err := inOrganization(t, may, "INSERT INTO sample.notes (id, organization_id, unit_kind, unit_id, title, created_by) VALUES ($1, $2, 'branch', $3, 'x', $4)", uuid.New(), la.id, la.cn01.ID, uuid.New())
		wantRefused(t, err, "42501", refused)
	})
	t.Run("add a log entry", func(t *testing.T) {
		_, err := inOrganization(t, may, "INSERT INTO core.log_entries (id, organization_id, event, result) VALUES ($1, $2, 'record_changed', 'allowed')", uuid.New(), la.id)
		wantRefused(t, err, "42501", refused)
	})
	t.Run("add an action result", func(t *testing.T) {
		_, err := inOrganization(t, may, "INSERT INTO core.action_results (scope_id, action_id, content_hash) VALUES ($1, $2, '\\x00')", la.id, uuid.New())
		wantRefused(t, err, "42501", refused)
	})
	t.Run("move an own note", func(t *testing.T) {
		_, err := inOrganization(t, may, "UPDATE sample.notes SET organization_id = $2 WHERE id = $1", addNote(t, may, may.cn01, "Mây"), la.id)
		wantRefused(t, err, "42501", refused)
	})
}

func TestTC0_05_BR04_LinkToAnotherOrganizationIsRefused(t *testing.T) {
	t.Parallel()
	may, la := newCafe(), newCafe()
	const link = "INSERT INTO sample.comments (id, organization_id, note_id) VALUES ($1, $2, $3)"
	if _, err := inOrganization(t, may, link, uuid.New(), may.id, addNote(t, may, may.cn01, "Mây")); err != nil {
		t.Fatalf("link to an own note: %v", err)
	}
	_, err := inOrganization(t, may, link, uuid.New(), may.id, addNote(t, la, la.cn01, "Lá"))
	wantRefused(t, err, "23503", "foreign key")
}

func TestTC0_06_BR04_ReusedConnectionKeepsNothing(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]error{"after success": nil, "after a failure": errors.New("stop")} {
		t.Run(name, func(t *testing.T) {
			single, err := db.Open(t.Context(), server.AppURL+"&pool_max_conns=1")
			if err != nil {
				t.Fatal(err)
			}
			defer single.Close()
			may, la := newCafe(), newCafe()
			mayNote, laNote := addNote(t, may, may.cn01, "Mây"), addNote(t, la, la.cn01, "Lá")

			var first int
			err = single.InOrganization(t.Context(), may.id, func(tx pgx.Tx) error {
				if err := tx.QueryRow(t.Context(), "SELECT pg_backend_pid() FROM sample.notes WHERE id = $1", mayNote).Scan(&first); err != nil {
					t.Error(err)
				}
				return end
			})
			if !errors.Is(err, end) {
				t.Fatal(err)
			}
			ids, second := visibleNotes(t, single, la)
			if first != second {
				t.Fatalf("connections %d and %d differ, the test proves nothing", first, second)
			}
			if !slices.Equal(ids, []uuid.UUID{laNote}) {
				t.Errorf("Lá Tea sees %d records (that of Mây Coffee: %v), want only its own", len(ids), slices.Contains(ids, mayNote))
			}
		})
	}
}

func TestTC0_06_BR04_SettingEndsWithTheTransaction(t *testing.T) {
	t.Parallel()
	single, err := db.Open(t.Context(), server.AppURL+"&pool_max_conns=1")
	if err != nil {
		t.Fatal(err)
	}
	defer single.Close()
	may := newCafe()
	addNote(t, may, may.cn01, "Mây")
	const look = "SELECT COALESCE(current_setting('app.organization_id', true), ''), (SELECT count(*) FROM sample.notes)"
	var stated string
	var rows int

	// The connection is kept to look at it after InOrganization gave it back. Nothing else uses this pool.
	var conn *pgx.Conn
	if err := single.InOrganization(t.Context(), may.id, func(tx pgx.Tx) error {
		conn = tx.Conn()
		return tx.QueryRow(t.Context(), look).Scan(&stated, &rows)
	}); err != nil {
		t.Fatal(err)
	}
	if stated != may.id.String() || rows != 1 {
		t.Fatalf("inside the transaction: organization = %q, %d rows, want Mây Coffee and 1", stated, rows)
	}
	if err := conn.QueryRow(t.Context(), look).Scan(&stated, &rows); err != nil {
		t.Fatal(err)
	}
	if stated != "" || rows != 0 {
		t.Errorf("after the transaction: organization = %q, %d rows, want none", stated, rows)
	}
}

func TestTC0_07_BR07_OwnerOfTwoOrganizationsWorksInOne(t *testing.T) {
	t.Parallel()
	may, bep := newCafe(), newCafe()
	note := addNote(t, bep, bep.cn01, "Doanh thu Bếp Nhà")
	inMay := may.person(grant(may.whole, "notes.view", "notes.edit", "notes.approve"))
	inBep := inMay
	inBep.OrganizationID, inBep.Grants = bep.id, []access.Grant{grant(bep.whole, "notes.view")}

	api := newClient(t, inBep)
	wantStatus(t, api.call(t, inBep, http.MethodGet, "/notes/"+note.String(), ""), http.StatusOK)

	api.actors.Set(inMay)
	wantError(t, api.call(t, inMay, http.MethodGet, "/notes/"+note.String(), ""), apierror.NotFound)
	wantError(t, api.call(t, inMay, http.MethodPatch, "/notes/"+note.String(), `{"title":"x"}`), apierror.NotFound)
	wantError(t, api.call(t, inMay, http.MethodPost, "/notes/"+note.String()+"/approve", ""), apierror.NotFound)
}

// TC-0.10 also checks the sentence of BR-521 that the creator keeps no access.
func TestTC0_10_BR521_RecordStaysWhenCreatorLeaves(t *testing.T) {
	t.Parallel()
	may := newCafe()
	lan := may.person(grant(may.cn01, "notes.view", "notes.edit"))
	ha := may.person(grant(may.cn01, "notes.view"))
	api := newClient(t, lan, ha)
	added := api.call(t, lan, http.MethodPost, "/notes", noteBody(t, "Chi phí", "0912346789", may.cn01))
	wantStatus(t, added, http.StatusCreated)
	note := decode[struct{ ID uuid.UUID }](t, added).ID

	lan.Grants = nil
	api.actors.Set(lan)

	var unit, creator uuid.UUID
	err := server.App.InOrganization(t.Context(), may.id, func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(), "SELECT unit_id, created_by FROM sample.notes WHERE id = $1", note).Scan(&unit, &creator)
	})
	if err != nil || unit != may.cn01.ID || creator != lan.AccountID {
		t.Errorf("unit = %s, creator = %s (error %v), want CN01 %s and Lan %s", unit, creator, err, may.cn01.ID, lan.AccountID)
	}
	wantStatus(t, api.call(t, ha, http.MethodGet, "/notes/"+note.String(), ""), http.StatusOK)
	wantError(t, api.call(t, lan, http.MethodGet, "/notes/"+note.String(), ""), apierror.NotFound)
}

func TestTC0_01_BR04_CatalogEveryBusinessTableIsProtected(t *testing.T) {
	t.Parallel()
	rows, err := server.Owner.Query(t.Context(), `
		SELECT n.nspname || '.' || c.relname, a.attname, c.relrowsecurity, c.relforcerowsecurity,
		       COALESCE((SELECT bool_and(COALESCE(p.qual, p.with_check) LIKE '%' || a.attname || '%' AND COALESCE(p.with_check, p.qual) LIKE '%' || a.attname || '%')
		                 FROM pg_policies p WHERE p.schemaname = n.nspname AND p.tablename = c.relname), false)
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_attribute a ON a.attrelid = c.oid AND NOT a.attisdropped
		WHERE c.relkind IN ('r', 'p')
		  AND (a.attname = 'organization_id' OR (n.nspname, c.relname, a.attname) = ('core', 'action_results', 'scope_id'))`)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]string{}
	var table, column string
	var enabled, forced, policy bool
	if _, err := pgx.ForEachRow(rows, []any{&table, &column, &enabled, &forced, &policy}, func() error {
		found[table] = column
		if !enabled || !forced || !policy {
			t.Errorf("%s: row-level security enabled = %v, forced = %v, every policy checks %s = %v, want all true", table, enabled, forced, column, policy)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for table, column := range businessTables {
		if found[table] != column {
			t.Errorf("the catalog check did not find %s", table)
		}
	}
}

func TestTC0_05_BR04_CatalogEveryLinkContainsTheOrganization(t *testing.T) {
	t.Parallel()
	rows, err := server.Owner.Query(t.Context(), `
		SELECT f.conrelid::regclass || ' ' || f.conname,
		       EXISTS (SELECT 1 FROM unnest(f.conkey, f.confkey) AS k(here, there) WHERE k.here = a.attnum AND k.there = b.attnum)
		FROM pg_constraint f
		JOIN pg_attribute a ON a.attrelid = f.conrelid AND a.attname = 'organization_id' AND NOT a.attisdropped
		JOIN pg_attribute b ON b.attrelid = f.confrelid AND b.attname = 'organization_id' AND NOT b.attisdropped
		WHERE f.contype = 'f'`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	var name string
	var contains bool
	if _, err := pgx.ForEachRow(rows, []any{&name, &contains}, func() error {
		names = append(names, name)
		if !contains {
			t.Errorf("foreign key %s does not contain organization_id", name)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "sample.comments ") }) {
		t.Errorf("the catalog check did not find the link of sample.comments, only %v", names)
	}
}

func TestTC0_02_BR04_CatalogApplicationAccountCannotBypass(t *testing.T) {
	t.Parallel()
	conn, err := pgx.Connect(t.Context(), server.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(t.Context())
	var user string
	var super, bypass bool
	var owned, memberships int
	if err := conn.QueryRow(t.Context(), `
		SELECT rolname, rolsuper, rolbypassrls,
		       (SELECT count(*) FROM pg_class WHERE relowner = r.oid),
		       (SELECT count(*) FROM pg_auth_members WHERE member = r.oid)
		FROM pg_roles r WHERE rolname = current_user`).Scan(&user, &super, &bypass, &owned, &memberships); err != nil {
		t.Fatal(err)
	}
	if user != "fnb_app" || super || bypass || owned != 0 || memberships != 0 {
		t.Errorf("user = %s, superuser = %v, BYPASSRLS = %v, owned tables = %d, other roles = %d, want fnb_app without any of them", user, super, bypass, owned, memberships)
	}
}
