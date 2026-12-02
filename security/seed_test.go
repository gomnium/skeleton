package security

import (
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gomnium/gomnium/auth"
)

func TestSeedRequiresAllExplicitPasswordsBeforeStorage(t *testing.T) {
	// Nil dependencies prove validation completes before creating any account.
	r := &Runtime{development: true}
	for _, role := range []string{"EMPLOYEE", "MANAGER", "ADMINISTRATOR"} {
		t.Setenv("GOMNIUM_DEMO_"+role+"_PASSWORD", "")
		t.Setenv("GOMNIUM_DEMO_"+role+"_LOGIN", "")
	}
	if err := r.SeedDevelopment(t.Context(), nil); err == nil {
		t.Fatal("missing passwords accepted")
	}
	t.Setenv("GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD", auth.Random())
	t.Setenv("GOMNIUM_DEMO_EMPLOYEE_PASSWORD", auth.Random())
	if err := r.SeedDevelopment(t.Context(), nil); err == nil || !strings.Contains(err.Error(), "manager") {
		t.Fatal("missing final password not rejected", err)
	}
	t.Setenv("GOMNIUM_DEMO_MANAGER_PASSWORD", auth.Random())
	t.Setenv("GOMNIUM_DEMO_EMPLOYEE_LOGIN", "administrator")
	if err := r.SeedDevelopment(t.Context(), nil); err == nil || !strings.Contains(err.Error(), "distinct") {
		t.Fatal("duplicate role account accepted", err)
	}
}

func TestSeedRejectsProductionBeforeStorage(t *testing.T) {
	for _, r := range []*Runtime{nil, {}} {
		if err := r.SeedDevelopment(t.Context(), nil); err == nil || !strings.Contains(err.Error(), "development environment") {
			t.Fatal("production seed accepted", err)
		}
	}
}

func TestProductionRuntimeCannotSeed(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	runtime, err := New(db, "https://example.test", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.SeedDevelopment(t.Context(), db); err == nil || !strings.Contains(err.Error(), "development environment") {
		t.Fatal("production runtime seed accepted", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
