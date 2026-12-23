package tests

import (
	"os"
	"testing"

	"fnb/server/tests/testdb"
)

// server is the real database shared by the tests of this package. Each test uses its own new organizations.
var server *testdb.Server

func TestMain(m *testing.M) {
	os.Exit(testdb.Main(m, func(s *testdb.Server) { server = s }))
}

func TestDatabaseStarts(t *testing.T) {
	if err := server.App.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
}
