//go:build integration && !localreview

package tests

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/gomnium/gomnium/database/postgres"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"os"
	"testing"
	"time"
)

func postgresFixture(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("GOMNIUM_TEST_POSTGRES_SERVICE") == "1" {
		return postgresServiceFixture(t, "")
	}

	ctx := t.Context()
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: testcontainers.ContainerRequest{
		Image: "postgres:18-alpine", ExposedPorts: []string{"5432/tcp"},
		Env:        map[string]string{"POSTGRES_USER": "skeleton_test", "POSTGRES_PASSWORD": "disposable_test_only", "POSTGRES_DB": "skeleton_test"},
		WaitingFor: wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(time.Minute),
	}, Started: true})
	check(t, err)
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		check(t, container.Terminate(cleanup))
	})
	host, err := container.Host(ctx)
	check(t, err)
	port, err := container.MappedPort(ctx, "5432/tcp")
	check(t, err)
	db, err := postgres.New(postgres.Options{URL: fmt.Sprintf("postgres://skeleton_test:disposable_test_only@%s:%s/skeleton_test?sslmode=disable", host, port.Port())})
	check(t, err)
	t.Cleanup(func() { check(t, db.Close()) })
	check(t, db.PingContext(ctx))
	return db
}
