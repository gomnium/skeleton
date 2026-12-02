package tests

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gomnium/gomnium/database/migrate"
	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/migrations"
	"github.com/gomnium/skeleton/models"
	"github.com/gomnium/skeleton/models/ent"
)

func TestNativeValidationBeforeSQL(t *testing.T) {
	b, _ := mockBackend(t)
	for _, fn := range []func() error{
		func() error {
			_, err := b.Client.Employee.Create().SetFirstName("A").SetLastName("B").SetEmail("a@example.test").SetStatus("removed").Save(t.Context())
			return err
		},
		func() error {
			_, err := b.Client.Employee.Create().SetFirstName("A").SetLastName("B").SetEmail("a@example.test").SetSalary(orm.Decimal("1.001")).Save(t.Context())
			return err
		},
		func() error {
			_, err := b.Client.Employee.Create().SetFirstName("A").SetLastName("B").SetEmail("a@example.test").SetSkills(orm.Set(`["secret"]`)).Save(t.Context())
			return err
		},
		func() error {
			_, err := b.Client.Project.Create().SetName("A").SetBudget(orm.Decimal("-1.00")).Save(t.Context())
			return err
		},
	} {
		if err := fn(); err == nil || !ent.IsValidationError(err) {
			t.Fatal("invalid native Ent write", err)
		}
	}
	for _, raw := range []string{`"2026-02-30"`, `"2026-01-01T00:00:00Z"`} {
		var date orm.Date
		if err := json.Unmarshal([]byte(raw), &date); err == nil {
			t.Fatal(raw)
		}
	}
	if _, err := orm.NewSet("go", "go"); err == nil {
		t.Fatal("duplicate set accepted")
	}
	value, err := orm.ParseDecimal("90071992547.99")
	check(t, err)
	raw, err := json.Marshal(value)
	check(t, err)
	if string(raw) != `"90071992547.99"` {
		t.Fatal(string(raw))
	}
	if err := b.Client.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationIntegrityAndNativeSchema(t *testing.T) {
	db, mock, err := sqlmock.New()
	check(t, err)
	defer db.Close()
	runner, err := migrations.New(db)
	check(t, err)
	check(t, runner.Validate())
	mock.ExpectQuery("SHOW server_version_num").WillReturnRows(sqlmock.NewRows([]string{"server_version_num"}).AddRow("180000"))
	desired, err := migrations.InitialSQL(t.Context(), db)
	check(t, err)
	actual, err := os.ReadFile("../migrations/00001_initial.sql")
	check(t, err)
	if string(desired) != string(actual) {
		t.Fatal("migration differs from generated native Ent schema")
	}
	for _, fragment := range []string{`numeric(12,2)`, `numeric(14,2)`, `"birth_date" date`, `"skills" jsonb`, `employee_projects`, `employee_status_choices`, `employees_email_key`, `departments_name_key`} {
		if !strings.Contains(string(actual), fragment) {
			t.Fatal("missing DDL", fragment)
		}
	}
	sum, err := os.ReadFile("../migrations/atlas.sum")
	check(t, err)
	_, err = migrate.New(db, fstest.MapFS{"00001_initial.sql": {Data: append(actual, []byte("-- tampered\n")...)}, "atlas.sum": {Data: sum}}, "test_revisions", "employees")
	if !errors.Is(err, migrate.ErrIntegrity) {
		t.Fatal("tampered history accepted", err)
	}
	check(t, mock.ExpectationsWereMet())
}

func TestCancellationReachesORMDriver(t *testing.T) {
	b, mock := mockBackend(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := b.Client.QueryEmployee().All(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	check(t, mock.ExpectationsWereMet())
}

func TestApplicationConstructorsRejectMissingDependencies(t *testing.T) {
	if _, err := models.NewClient(nil, "postgres"); err == nil {
		t.Fatal("nil pool accepted")
	}
	db, _, err := sqlmock.New()
	check(t, err)
	defer db.Close()
	client, err := models.NewClient(db, "postgres")
	check(t, err)
	check(t, client.Close())
	check(t, db.PingContext(t.Context()))
}

func TestReadinessRejectsUnmigratedDatabase(t *testing.T) {
	db, mock, err := sqlmock.New()
	check(t, err)
	defer db.Close()
	mock.ExpectQuery(`SELECT to_regclass`).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	if err = migrations.CheckApplied(t.Context(), db); err == nil {
		t.Fatal("unmigrated application reported ready")
	}
	check(t, mock.ExpectationsWereMet())
}
