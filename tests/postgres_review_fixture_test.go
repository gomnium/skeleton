//go:build localreview && !integration

package tests

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Local review uses the launcher's private PostgreSQL socket. The shared fixture
// creates an isolated database per test, just like the disposable CI service.
func postgresFixture(t *testing.T) *sql.DB {
	t.Helper()
	socket := os.Getenv("GOMNIUM_TEST_POSTGRES_SOCKET")
	if filepath.Dir(socket) != "/tmp" || !strings.HasPrefix(filepath.Base(socket), "gomnium-pg.") || filepath.Clean(socket) != socket {
		t.Fatal("the macOS review launcher must supply its private PostgreSQL socket")
	}
	return postgresServiceFixture(t, socket)
}
