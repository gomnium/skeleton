//go:build integration

package tests

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	"github.com/gomnium/gomnium/auth/rbac"
	rbmodels "github.com/gomnium/gomnium/auth/rbac/store/orm/models"
	"github.com/gomnium/gomnium/auth/session"
	sessions "github.com/gomnium/gomnium/auth/session/postgres"
	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/router/stdlib"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/internal/demo"
	"github.com/gomnium/skeleton/migrations"
	"github.com/gomnium/skeleton/models"
	"github.com/gomnium/skeleton/modules/directory"
	"github.com/google/uuid"
)

func TestPhase2PostgresAuthRBACAndCRUD(t *testing.T) {
	db := postgresFixture(t) // Real PostgreSQL is required; failures are never passing skips.
	ctx := t.Context()
	appMigration, err := migrations.New(db)
	check(t, err)
	_, err = appMigration.Up(ctx)
	check(t, err)
	runners, err := security.Migrations(db)
	check(t, err)
	for _, r := range runners {
		_, err = r.Up(ctx)
		check(t, err)
		again, e := r.Up(ctx)
		check(t, e)
		if len(again) != 0 {
			t.Fatal("non-idempotent migration")
		}
		check(t, r.CheckReady(ctx))
	}
	check(t, appMigration.CheckReady(ctx))
	rt, err := security.New(db, "http://127.0.0.1:8080", true)
	check(t, err)
	passwords := map[string]string{}
	for _, role := range []string{"employee", "manager", "administrator"} {
		passwords[role] = auth.Random() + auth.Random()
		t.Setenv("GOMNIUM_DEMO_"+strings.ToUpper(role)+"_PASSWORD", passwords[role])
		t.Setenv("GOMNIUM_DEMO_"+strings.ToUpper(role)+"_LOGIN", role)
	}
	check(t, rt.SeedDevelopment(ctx))
	_, beforeHash, err := rt.Accounts.Credential(ctx, "administrator")
	check(t, err)
	check(t, rt.SeedDevelopment(ctx))
	_, afterHash, err := rt.Accounts.Credential(ctx, "administrator")
	check(t, err)
	if beforeHash != afterHash {
		t.Fatal("seed replaced existing credentials")
	}

	for _, query := range []struct {
		sql  string
		want int
	}{{"SELECT count(*) FROM public.gomnium_auth_users", 3}, {"SELECT count(*) FROM public.gomnium_rbac_roles", 3}} {
		var count int
		check(t, db.QueryRowContext(ctx, query.sql).Scan(&count))
		if count != query.want {
			t.Fatal("seed count", query.sql, count)
		}
	}
	client, err := models.NewClient(db, "postgres")
	check(t, err)
	defer client.Close()
	check(t, demo.Seed(ctx, client))
	check(t, demo.Seed(ctx, client))
	principals := map[string]auth.Principal{}
	for _, role := range []string{"employee", "manager", "administrator"} {
		p, e := rt.Service.Authenticate(ctx, rt.Local, auth.Credentials{Identifier: role, Password: passwords[role]})
		check(t, e)
		principals[role] = p
		for _, grant := range security.Grants("employee") {
			allow, e := rt.Authorizer.Check(ctx, p, grant)
			check(t, e)
			if !allow {
				t.Fatal("inherited employee grant", role, grant)
			}
		}
		allow, e := rt.Authorizer.Check(ctx, p, "employees.salary:read")
		check(t, e)
		if allow != (role != "employee") {
			t.Fatal("salary grant", role)
		}
	}
	admin := principals["administrator"]
	inspected, err := rt.PolicyStore.Inspect(ctx, admin, uuid.MustParse(admin.User().ID))
	check(t, err)
	if len(inspected.AssignedRoles) != 1 || len(inspected.EffectiveRoles) != 3 {
		t.Fatal("inheritance", inspected)
	}
	checkAdditiveSeedContract(t, db, rt, principals)
	r, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	b := backendOnRouter(t, client, r, rt)
	checkConcurrentEmployeeConflict(t, db, client, b, rt, admin)
	httpServer := httptest.NewServer(b.Handler)
	defer httpServer.Close()
	newClient := func() *http.Client {
		jar, e := cookiejar.New(nil)
		check(t, e)
		return &http.Client{Jar: jar, Timeout: 10 * time.Second}
	}
	targetURL := httpServer.URL
	send := func(c *http.Client, method, path, body string) (int, string) {
		t.Helper()
		q, e := http.NewRequest(method, targetURL+path, strings.NewReader(body))
		check(t, e)
		q.Header.Set("Content-Type", "application/json")
		q.Header.Set("Origin", "http://127.0.0.1:8080")
		resp, e := c.Do(q)
		check(t, e)
		data, e := io.ReadAll(resp.Body)
		check(t, e)
		check(t, resp.Body.Close())
		return resp.StatusCode, string(data)
	}
	browsers := map[string]*http.Client{}
	guest := newClient()
	if status, _ := send(guest, "GET", "/api/employees/grid/list", ""); status != 401 {
		t.Fatal(status)
	}
	if status, _ := send(guest, "POST", "/api/auth/login", `{"identifier":"employee","password":"invalid"}`); status != 401 {
		t.Fatal(status)
	}
	for _, role := range []string{"employee", "manager", "administrator"} {
		c := newClient()
		status, body := send(c, "POST", "/api/auth/login", `{"identifier":"`+role+`","password":"`+passwords[role]+`"}`)
		if status != 204 {
			t.Fatal(role, status, body)
		}
		browsers[role] = c
		status, body = send(c, "GET", "/api/auth/me", "")
		if status != 200 || !strings.Contains(body, principals[role].User().ID) {
			t.Fatal(status, body)
		}
		status, body = send(c, "GET", "/api/employees/grid/list", "")
		if status != 200 || strings.Contains(body, `"salary"`) != (role != "employee") {
			t.Fatal(role, status, body)
		}
		status, body = send(c, "POST", "/api/employees/grid/department_options", `{"pageSize":10}`)
		if status != 200 || !strings.Contains(body, "Engineering") {
			t.Fatal(status, body)
		}
		if role != "administrator" {
			status, _ = send(c, "POST", "/api/employees/grid/create", `{"first_name":"X","last_name":"Y","email":"bad@example.test","salary":"42.00"}`)
			if status != 403 {
				t.Fatal(role, status)
			}
			for _, body := range []string{`{"sort":[{"field":"salary","direction":"asc"}]}`, `{"filters":{"field":"salary","operator":"eq","value":"42.00"}}`} {
				status, _ = send(c, "POST", "/api/employees/grid/query", body)
				if status != 403 && status != 400 {
					t.Fatal(role, status)
				}
			}
		}
	}
	c := browsers["administrator"]
	status, body := send(c, "POST", "/api/employees/grid/create", `{"first_name":"Phase","last_name":"Two","email":"phase2@example.test","salary":"99000.99","department_id":1,"project_ids":[1,2]}`)
	if status != 201 {
		t.Fatal(status, body)
	}
	var created struct {
		ID int `json:"id"`
	}
	check(t, json.Unmarshal([]byte(body), &created))
	path := "/api/employees/grid/record/id/" + strconv.Itoa(created.ID)
	status, body = send(browsers["manager"], "GET", path, "")
	if status != 200 || !strings.Contains(body, `"salary":"99000.99"`) {
		t.Fatal(status, body)
	}
	status, body = send(browsers["employee"], "GET", path, "")
	if status != 200 || strings.Contains(body, "salary") {
		t.Fatal(status, body)
	}
	status, _ = send(browsers["manager"], "PATCH", path, `{"salary":"1.00"}`)
	if status != 403 {
		t.Fatal(status)
	}
	status, body = send(c, "PATCH", path, `{"last_name":"Updated","salary":"123.45","department_id":null,"birth_date":null,"project_ids":[]}`)
	if status != 200 {
		t.Fatal(status, body)
	}
	saved, err := client.QueryEmployee().Where(orm.Eq("ID", created.ID)).With(orm.With("Projects")).First(ctx)
	check(t, err)
	if saved.LastName != "Updated" || saved.Salary != "123.45" || saved.DepartmentID != nil || len(saved.Projects) != 0 {
		t.Fatal("update did not persist")
	}
	status, body = send(c, "PATCH", path, `{"department_id":999999}`)
	if status != 422 {
		t.Fatal(status, body)
	}
	status, _ = send(c, "PATCH", path, `{"project_ids":[999999]}`)
	if status != 422 {
		t.Fatal(status)
	}
	status, _ = send(c, "PATCH", path, `{"roles":["administrator"]}`)
	if status != 400 {
		t.Fatal(status)
	}
	status, _ = send(c, "PATCH", path, `{"email":"invalid"}`)
	if status != 422 {
		t.Fatal(status)
	}
	status, _ = send(c, "DELETE", path, "")
	if status != 204 {
		t.Fatal(status)
	}
	status, _ = send(c, "GET", path, "")
	if status != 404 {
		t.Fatal(status)
	}
	// A second independent Runtime resumes the same persistent cookie and grants.
	second, err := security.New(db, "http://127.0.0.1:8080", true)
	check(t, err)
	rr, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	secondBackend := backendOnRouter(t, client, rr, second)
	query := httptest.NewRequest("GET", "/api/auth/me", nil)
	u, err := http.NewRequest("GET", httpServer.URL, nil)
	check(t, err)
	oldCookies := c.Jar.Cookies(u.URL)
	for _, v := range oldCookies {
		query.AddCookie(v)
	}
	record := httptest.NewRecorder()
	secondBackend.Handler.ServeHTTP(record, query)
	if record.Code != 200 || !strings.Contains(record.Body.String(), "employees:read") || !strings.Contains(record.Body.String(), "employees.salary:read") {
		t.Fatal("session or RBAC grants did not persist", record.Code, record.Body.String())
	}
	otherDevice := newClient()
	status, body = send(otherDevice, "POST", "/api/auth/login", `{"identifier":"administrator","password":"`+passwords["administrator"]+`"}`)
	if status != 204 {
		t.Fatal(status, body)
	}
	status, _ = send(c, "POST", "/api/auth/logout", `{}`)
	if status != 204 {
		t.Fatal(status)
	}
	record = httptest.NewRecorder()
	secondBackend.Handler.ServeHTTP(record, query)
	if record.Code != 401 {
		t.Fatal("revoked session accepted", record.Code)
	}
	if status, _ := send(otherDevice, "GET", "/api/employees/grid/list", ""); status != 401 {
		t.Fatal("other device survived account logout", status)
	}
	if status, _ := send(c, "GET", "/api/employees/grid/list", ""); status != 401 {
		t.Fatal("cookie jar after logout", status)
	}
	if status, _ := send(c, "POST", "/api/auth/logout", `{}`); status != 401 {
		t.Fatal("repeat logout", status)
	}
	// A failed SCS deletion still revokes the persistent account receipt.
	persistentStore, err := sessions.New(sessions.Options{DB: db})
	check(t, err)
	failingStore := &failingSessionStore{Store: persistentStore}
	raw := scs.New()
	raw.Store = failingStore
	failingBrowser, err := session.New(session.Options{Manager: raw, Origin: "http://127.0.0.1:8080", AllowLocalhost: true})
	check(t, err)
	failingRuntime := *rt
	failingRuntime.Browser = failingBrowser
	// Construct the adapter from this Browser while keeping real Auth validation.
	failingRuntime.Authentication, err = authentication.New(rt.Service, failingBrowser)
	check(t, err)
	failingRouter, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	failingBackend := backendOnRouter(t, client, failingRouter, &failingRuntime)
	failingServer := httptest.NewServer(failingBackend.Handler)
	defer failingServer.Close()
	// Login/logout requests use the same send helper and persistent cookie jar.
	targetURL = failingServer.URL
	failingClient := newClient()
	status, body = send(failingClient, "POST", "/api/auth/login", `{"identifier":"administrator","password":"`+passwords["administrator"]+`"}`)
	if status != 204 {
		t.Fatal(status, body)
	}
	failingStore.failDelete.Store(true)
	status, body = send(failingClient, "POST", "/api/auth/logout", `{}`)
	if status != 503 || strings.Contains(body, "private") {
		t.Fatal(status, body)
	}
	if status, _ := send(failingClient, "GET", "/api/employees/grid/list", ""); status != 401 {
		t.Fatal("failed browser deletion left usable revoked receipt", status)
	}
	targetURL = httpServer.URL
	// Expired and random tokens must not resume, including across managers.
	_, err = db.ExecContext(ctx, "UPDATE public.gomnium_auth_sessions SET expiry = now() - interval '1 second'")
	check(t, err)
	status, _ = send(browsers["manager"], "GET", "/api/employees/grid/list", "")
	if status != 401 {
		t.Fatal("expired session", status)
	}
	query = httptest.NewRequest("GET", "/api/employees/grid/list", nil)
	query.AddCookie(&http.Cookie{Name: "gomnium-dev", Value: auth.Random()})
	record = httptest.NewRecorder()
	secondBackend.Handler.ServeHTTP(record, query)
	if record.Code != 401 {
		t.Fatal("invalid session", record.Code)
	}
}

// Public guarded APIs retain unrelated data and restore missing declared entries.
// Additive policy deliberately keeps grants outside the current matrix.
func checkAdditiveSeedContract(t *testing.T, db *sql.DB, rt *security.Runtime, principals map[string]auth.Principal) {
	t.Helper()
	ctx := t.Context()
	admin := principals["administrator"]
	inventory, err := rbmodels.NewClient(db, "postgres")
	check(t, err)
	defer inventory.Close()
	employee, err := inventory.QueryRole().Where(orm.Eq("Key", "employee")).First(ctx)
	check(t, err)
	manager, err := inventory.QueryRole().Where(orm.Eq("Key", "manager")).First(ctx)
	check(t, err)
	extraRole, err := rt.PolicyStore.CreateRole(ctx, admin, rbac.RoleInput{Key: "operator", Name: "Operator"})
	check(t, err)
	extra, err := rt.PolicyStore.CreatePermission(ctx, admin, "operator:read", "Operator owned")
	check(t, err)
	check(t, rt.PolicyStore.GrantPermission(ctx, admin, extraRole.ID, extra.ID))
	check(t, rt.PolicyStore.GrantPermission(ctx, admin, employee.ID, extra.ID))
	// Delete a declared role and revoke a declared grant: rerunning must restore both.
	check(t, rt.PolicyStore.DeleteRole(ctx, admin, manager.ID))
	read, err := inventory.QueryPermission().Where(orm.Eq("Key", "employees:read")).First(ctx)
	check(t, err)
	check(t, rt.PolicyStore.RevokePermission(ctx, admin, employee.ID, read.ID))
	for range 2 {
		check(t, rt.SeedDevelopment(ctx))
	}
	for _, p := range principals {
		for _, key := range []string{"employees:read", "operator:read"} {
			allow, err := rt.Authorizer.Check(ctx, p, key)
			check(t, err)
			if !allow {
				t.Fatal("additive seed lost grant", p.User().ID, key)
			}
		}
	}
	kept, err := inventory.QueryRole().Where(orm.Eq("ID", extraRole.ID)).Count(ctx)
	check(t, err)
	if kept != 1 {
		t.Fatal("operator role removed")
	}
	// Explicit exact revocation is supported; removing the ancestor's grant removes
	// its inherited access too, without deleting the definition or operator grant.
	check(t, rt.PolicyStore.RevokePermission(ctx, admin, employee.ID, extra.ID))
	for _, p := range principals {
		allow, err := rt.Authorizer.Check(ctx, p, "operator:read")
		check(t, err)
		if allow {
			t.Fatal("inherited revoked grant survived")
		}
	}
}

func checkConcurrentEmployeeConflict(t *testing.T, db *sql.DB, client *models.Client, b backend, rt *security.Runtime, admin auth.Principal) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	service, err := directory.NewEmployeeService(client)
	check(t, err)
	service.Grid, service.Authorizer = b.Employees, rt.Authorizer
	before, err := client.QueryEmployee().Where(orm.Eq("ID", 1)).First(ctx)
	check(t, err)
	competing, err := db.BeginTx(ctx, nil)
	check(t, err)
	defer competing.Rollback()
	_, err = competing.ExecContext(ctx, `UPDATE employees SET last_name = 'Committed competitor' WHERE id = 1`)
	check(t, err)
	done := make(chan error, 1)
	losingName, losingEmail := "Losing mutation", "must-rollback@example.test"
	go func() {
		_, err := service.Save(ctx, admin, 1, directory.EmployeeInput{LastName: &losingName, Email: &losingEmail})
		done <- err
	}()
	// Wait until Save has read its serializable snapshot and is blocked on the
	// competing row lock. PostgreSQL observation makes this deterministic.
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiting bool
		err = db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock' AND query LIKE 'UPDATE "employees"%')`).Scan(&waiting)
		check(t, err)
		if waiting {
			break
		}
		select {
		case err := <-done:
			t.Fatal("mutation did not wait on competing lock", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-ticker.C:
		}
	}
	check(t, competing.Commit())
	select {
	case err = <-done:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	var state interface{ SQLState() string }
	if !errors.As(err, &state) || state.SQLState() != "40001" {
		t.Fatal("expected real serialization failure", err)
	}
	after, err := client.QueryEmployee().Where(orm.Eq("ID", 1)).First(ctx)
	check(t, err)
	if after.LastName != "Committed competitor" || after.Email != before.Email {
		t.Fatal("failed transaction leaked writes")
	}
}

// Injection is atomic because the HTTP server calls the store on another goroutine.
type failingSessionStore struct {
	scs.Store
	failDelete atomic.Bool
}

func (s *failingSessionStore) Delete(token string) error {
	if s.failDelete.Load() {
		return errors.New("private store deletion failure")
	}
	return s.Store.Delete(token)
}
