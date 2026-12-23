// Package testdb starts one real PostgreSQL for a test program. It never imitates the database.
package testdb

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"fnb/server/internal/core/db"
	"fnb/server/migrations"
)

// Image is the version used in production (deploy/compose.yaml).
const Image = "postgres:18-alpine"

//go:embed sample.sql
var sampleSchema string

// Server is the running database. App connects as fnb_app, Owner may see everything and is only for preparing and checking.
type Server struct {
	App       *db.DB
	Owner     *pgxpool.Pool
	AppURL    string
	container *postgres.PostgresContainer
}

// Main starts the database, runs the tests of the package and stops it. Call it from TestMain.
func Main(m *testing.M, use func(*Server)) int {
	ctx := context.Background()
	s, err := start(ctx)
	if s != nil && s.container != nil {
		defer func() { _ = testcontainers.TerminateContainer(s.container) }()
	}
	if err != nil {
		fmt.Println("testdb:", err)
		return 1
	}
	defer s.App.Close()
	defer s.Owner.Close()
	use(s)
	return m.Run()
}

func start(ctx context.Context) (*Server, error) {
	s := &Server{}
	var err error
	s.container, err = postgres.Run(ctx, Image, postgres.WithDatabase("fnb"), postgres.WithUsername("owner"), postgres.WithPassword("owner"), postgres.BasicWaitStrategies(),
		// Test data may be lost at any time, so the database runs in memory without waiting for the disk.
		testcontainers.WithTmpfs(map[string]string{"/var/lib/postgresql": "rw"}), testcontainers.WithCmdArgs("-c", "fsync=off", "-c", "synchronous_commit=off"))
	if err != nil {
		return s, err
	}
	ownerURL, err := s.container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return s, err
	}
	std, err := sql.Open("pgx", ownerURL)
	if err != nil {
		return s, err
	}
	defer std.Close()
	if err := migrations.Up(ctx, std); err != nil {
		return s, err
	}
	if _, err := std.ExecContext(ctx, sampleSchema+"; ALTER ROLE fnb_app LOGIN PASSWORD 'app'"); err != nil {
		return s, err
	}
	s.AppURL = strings.Replace(ownerURL, "owner:owner@", "fnb_app:app@", 1)
	if s.Owner, err = pgxpool.New(ctx, ownerURL); err != nil {
		return s, err
	}
	s.App, err = db.Open(ctx, s.AppURL)
	return s, err
}

// Dump exports the whole database as text, as a stolen backup would.
func (s *Server) Dump(ctx context.Context) (string, error) {
	code, out, err := s.container.Exec(ctx, []string{"pg_dump", "-U", "owner", "--inserts", "fnb"}, exec.Multiplexed())
	if err != nil {
		return "", err
	}
	text, err := io.ReadAll(out)
	if err == nil && code != 0 {
		err = fmt.Errorf("pg_dump: %s", text)
	}
	return string(text), err
}
