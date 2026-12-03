//go:build integration || localreview

package tests

import (
	"context"
	"crypto/rand"
	"database/sql"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gomnium/gomnium/database/postgres"
)

// GitLab starts a disposable PostgreSQL service per job. Each scenario receives
// its own random database, preserving the isolation of the local containers.
// The review launcher can instead supply its private Unix socket. Both paths create
// a new randomly named database and only remove the one created by this fixture.
func postgresServiceFixture(t *testing.T, socket string) *sql.DB {
	t.Helper()
	dsn := func(name string) string {
		if socket == "" {
			return "postgres://skeleton_test:disposable_test_only@postgres:5432/" + name + "?sslmode=disable"
		}
		u := url.URL{Scheme: "postgres", Path: "/" + name, RawQuery: url.Values{"host": {socket}, "port": {"5432"}, "user": {"gomnium"}, "sslmode": {"disable"}}.Encode()}
		return u.String()
	}
	admin, err := postgres.New(postgres.Options{URL: dsn("postgres")})
	check(t, err)
	t.Cleanup(func() { check(t, admin.Close()) })
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	for {
		if err = admin.PingContext(ctx); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("disposable PostgreSQL service did not become ready")
		case <-time.After(250 * time.Millisecond):
		}
	}
	// rand.Text contains only ASCII letters/digits; the fixed prefix makes this
	// a safe unquoted identifier. Never derive SQL identifiers from CI input.
	name := "skeleton_" + strings.ToLower(rand.Text())
	_, err = admin.ExecContext(ctx, "CREATE DATABASE "+name)
	check(t, err)
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 30*time.Second)
		defer stop()
		_, err := admin.ExecContext(cleanup, "DROP DATABASE "+name+" WITH (FORCE)")
		check(t, err)
	})
	db, err := postgres.New(postgres.Options{URL: dsn(name)})
	check(t, err)
	t.Cleanup(func() { check(t, db.Close()) })
	check(t, db.PingContext(ctx))
	return db
}
