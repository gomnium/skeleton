//go:build integration

package tests

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gomnium/gomnium/database/postgres"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/gomnium/server"
	"github.com/gomnium/skeleton/migrations"
	"github.com/gomnium/skeleton/models"
	"github.com/gomnium/skeleton/models/ent"
	"github.com/gomnium/skeleton/services"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func postgresFixture(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("GOMNIUM_TEST_POSTGRES_SERVICE") == "1" {
		return postgresServiceFixture(t)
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

// GitLab starts a disposable PostgreSQL service per job. Each scenario receives
// its own random database, preserving the isolation of the local containers.
// No developer-provided database URL or host daemon access is accepted here.
func postgresServiceFixture(t *testing.T) *sql.DB {
	t.Helper()
	admin, err := postgres.New(postgres.Options{URL: "postgres://skeleton_test:disposable_test_only@postgres:5432/postgres?sslmode=disable"})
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
	db, err := postgres.New(postgres.Options{URL: "postgres://skeleton_test:disposable_test_only@postgres:5432/" + name + "?sslmode=disable"})
	check(t, err)
	t.Cleanup(func() { check(t, db.Close()) })
	check(t, db.PingContext(ctx))
	return db
}

func TestPostgresPersistenceMigrationsAndHTTP(t *testing.T) {
	db := postgresFixture(t)
	ctx := t.Context()
	runner, err := migrations.New(db)
	check(t, err)
	versions, err := runner.Up(ctx)
	check(t, err)
	if len(versions) != 1 || versions[0] != "00001" {
		t.Fatal(versions)
	}
	versions, err = runner.Up(ctx)
	check(t, err)
	if len(versions) != 0 {
		t.Fatal("migration not idempotent", versions)
	}
	version, err := runner.GetDBVersion(ctx)
	check(t, err)
	if version != runner.LatestVersion() {
		t.Fatal(version)
	}
	client, err := models.NewClient(db, "postgres")
	check(t, err)
	check(t, services.Seed(ctx, client))
	check(t, services.Seed(ctx, client))
	for _, tc := range []struct {
		name  string
		count func(context.Context) (int, error)
		want  int
	}{
		{"employees", client.QueryEmployee().Count, 100}, {"departments", client.QueryDepartment().Count, 8}, {"projects", client.QueryProject().Count, 20},
	} {
		n, e := tc.count(ctx)
		check(t, e)
		if n != tc.want {
			t.Fatal(tc.name, n)
		}
	}
	employee, err := client.QueryEmployee().Where(orm.Eq("Email", "employee002@example.test")).With(orm.With("Department"), orm.With("Projects")).First(ctx)
	check(t, err)
	if employee.Department == nil || len(employee.Projects) != 2 || employee.BirthDate == nil || string(employee.Salary) == "" {
		t.Fatal("missing persisted relations/native values")
	}
	department, err := client.QueryDepartment().Where(orm.Eq("ID", employee.Department.ID)).With(orm.With("Employees")).First(ctx)
	check(t, err)
	if len(department.Employees) == 0 {
		t.Fatal("missing inverse department edge")
	}
	project, err := client.QueryProject().Where(orm.Eq("ID", employee.Projects[0].ID)).With(orm.With("Employees")).First(ctx)
	check(t, err)
	if len(project.Employees) == 0 {
		t.Fatal("missing inverse project edge")
	}
	copy := models.Employee{FirstName: "Duplicate", LastName: "Test", Email: employee.Email, Salary: orm.Decimal("0.00")}
	err = copy.Create(ctx, client)
	if !ent.IsConstraintError(err) {
		t.Fatal("unique email not enforced", err)
	}
	dupDepartment := models.Department{Name: department.Name}
	if err = dupDepartment.Create(ctx, client); !ent.IsConstraintError(err) {
		t.Fatal("unique department not enforced", err)
	}
	date, err := orm.ParseDate("2000-02-29")
	check(t, err)
	salary, err := orm.ParseDecimal("9007199254.99")
	check(t, err)
	skills, err := orm.NewSet("sql", "go")
	check(t, err)
	roundtrip := models.Employee{FirstName: "Exact", LastName: "Roundtrip", Email: "roundtrip@example.test", BirthDate: &date, Salary: salary, Skills: skills}
	check(t, roundtrip.Create(ctx, client))
	loaded, err := client.QueryEmployee().Where(orm.Eq("ID", roundtrip.ID)).First(ctx)
	check(t, err)
	if loaded.Salary != salary || loaded.BirthDate == nil || *loaded.BirthDate != date || loaded.Skills != skills {
		t.Fatal("native value roundtrip lost precision")
	}
	check(t, roundtrip.Delete(ctx, client))
	ctxCanceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = client.QueryEmployee().All(ctxCanceled)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	cfg := server.DefaultConfig()
	cfg.App.Name = "Gomnium Skeleton integration"
	cfg.Server.Port = 0
	cfg.Server.Banner.Enabled = false
	cfg.Database.Default = "main"
	app, err := server.New(server.Options{Config: cfg, Databases: map[string]server.DatabaseResource{"main": {DB: db}}, Checks: []server.Check{func(check context.Context) error { return migrations.CheckApplied(check, db) }}})
	check(t, err)
	t.Cleanup(func() {
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		check(t, app.Shutdown(shutdown))
	})
	check(t, app.Init(ctx))
	b := backendOnRouter(t, client, app.Router())
	check(t, app.Start(ctx))
	for _, path := range []string{"/api/employees", "/health/live", "/health/ready"} {
		httpClient := http.Client{Timeout: 3 * time.Second}
		response, e := httpClient.Get("http://" + app.Address() + path)
		check(t, e)
		check(t, response.Body.Close())
		if response.StatusCode != 200 {
			t.Fatal(path, response.StatusCode)
		}
	}
	for _, resource := range []string{"employees", "departments", "projects"} {
		for _, path := range []string{"/api/" + resource, "/api/" + resource + "/1", "/api/grids/" + resource + "/schema"} {
			w := httptest.NewRecorder()
			b.Handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if w.Code != 200 || strings.Contains(w.Body.String(), "salary") {
				t.Fatal(path, w.Code, w.Body.String())
			}
		}
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/grids/"+resource+"/query", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		b.Handler.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	keys := map[string]bool{}
	for page := 1; page <= 10; page++ {
		out, e := b.Employees.Query(ctx, testPrincipal(t, "employee"), grid.Request{Page: page})
		check(t, e)
		if len(out.Rows) != 10 || *out.Pagination.TotalRows != 100 || *out.Pagination.TotalPages != 10 || out.Pagination.HasNext != (page < 10) || out.Pagination.HasPrevious != (page > 1) {
			t.Fatal(out.Pagination)
		}
		for _, row := range out.Rows {
			if keys[row.Key] {
				t.Fatal("unstable duplicate key", row.Key)
			}
			keys[row.Key] = true
		}
	}
	if len(keys) != 100 {
		t.Fatal(len(keys))
	}
	dateCount := 0
	for i := range 100 {
		year := 1975 + i%30
		if year >= 1980 && year <= 2000 && i%11 != 0 {
			dateCount++
		}
	}
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{`{"filters":{"field":"first_name","operator":"eq","value":"Anna"}}`, 10},
		{`{"filters":{"field":"last_name","operator":"contains","value":"Bau"}}`, 21},
		{`{"filters":{"field":"status","operator":"eq","value":"archived"}}`, 20},
		{`{"filters":{"and":[{"field":"status","operator":"eq","value":"active"},{"field":"skills","operator":"containsAny","value":["go"]}]}}`, 20},
		{`{"filters":{"or":[{"field":"first_name","operator":"eq","value":"Anna"},{"field":"first_name","operator":"eq","value":"Ben"}]}}`, 20},
		{`{"filters":{"field":"birth_date","operator":"between","value":["1980-01-01","2000-12-31"]}}`, dateCount},
		{`{"filters":{"field":"first_name","operator":"eq","value":"Missing"}}`, 0},
	} {
		var req grid.Request
		check(t, json.Unmarshal([]byte(tc.raw), &req))
		out, e := b.Employees.Query(ctx, testPrincipal(t, "employee"), req)
		check(t, e)
		if *out.Pagination.TotalRows != tc.want || len(out.Rows) != min(10, tc.want) {
			t.Fatal(tc.raw, out.Pagination, len(out.Rows))
		}
	}
	for _, size := range []int{10, 25, 50, 100} {
		out, e := b.Employees.Query(ctx, testPrincipal(t, "employee"), grid.Request{PageSize: size})
		check(t, e)
		if len(out.Rows) != size {
			t.Fatal(size, len(out.Rows))
		}
	}
	out, e := b.Employees.Query(ctx, testPrincipal(t, "employee"), grid.Request{Page: 11})
	check(t, e)
	if len(out.Rows) != 0 || out.Pagination.HasNext || !out.Pagination.HasPrevious {
		t.Fatal(out.Pagination)
	}
	for _, direction := range []grid.Direction{grid.Asc, grid.Desc} {
		out, e = b.Employees.Query(ctx, testPrincipal(t, "employee"), grid.Request{PageSize: 100, Sort: []grid.Sort{{Field: "last_name", Direction: direction}, {Field: "first_name", Direction: grid.Asc}}})
		check(t, e)
		for i := 1; i < len(out.Rows); i++ {
			previous, current := out.Rows[i-1].Values, out.Rows[i].Values
			lastA, lastB := previous["last_name"].(string), current["last_name"].(string)
			if direction == grid.Asc && lastA > lastB || direction == grid.Desc && lastA < lastB || lastA == lastB && previous["first_name"].(string) > current["first_name"].(string) {
				t.Fatal("database sort order", direction, previous, current)
			}
		}
	}
	var budgetQuery grid.Request
	check(t, json.Unmarshal([]byte(`{"sort":[{"field":"budget","direction":"desc"}],"filters":{"field":"budget","operator":"gte","value":"50000.00"}}`), &budgetQuery))
	out, e = b.Projects.Query(ctx, testPrincipal(t, "employee"), budgetQuery)
	check(t, e)
	if *out.Pagination.TotalRows != 12 || out.Rows[0].Values["budget"] != "105000.19" {
		t.Fatal(out)
	}
	options, err := b.Employees.Options(ctx, testPrincipal(t, "employee"), "department", grid.OptionsRequest{PageSize: 10, Search: "Eng"})
	check(t, err)
	if len(options.Options) != 1 || options.Options[0].Label != "Engineering" {
		t.Fatal(options)
	}
	// Separate migrated reference checks actual PostgreSQL schema equivalence.
	reference := postgresFixture(t)
	referenceRunner, err := migrations.New(reference)
	check(t, err)
	_, err = referenceRunner.Up(ctx)
	check(t, err)
	check(t, runner.Check(ctx, reference))
	check(t, app.Shutdown(ctx))
	if app.Ready(ctx) {
		t.Fatal("stopped server remained ready")
	}
	check(t, client.Close())
	check(t, db.PingContext(ctx))
}
