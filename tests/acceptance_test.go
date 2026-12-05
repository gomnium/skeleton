package tests

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"
	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/local"
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	authorization "github.com/gomnium/gomnium/auth/middleware/rbac"
	authpg "github.com/gomnium/gomnium/auth/postgres"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/auth/session"
	accounts "github.com/gomnium/gomnium/auth/store/orm"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/router/stdlib"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/models"
	"github.com/google/uuid"
)

type acceptanceCredentials struct {
	hash string
	ids  map[string]string
}

func (s acceptanceCredentials) Credential(_ context.Context, identifier string) (auth.User, string, error) {
	id, ok := s.ids[identifier]
	if !ok {
		return auth.User{}, "", auth.ErrUnknownIdentity
	}
	return auth.User{ID: id}, s.hash, nil
}

type acceptancePermissions map[string]auth.Principal

func (s acceptancePermissions) Check(ctx context.Context, p auth.Principal, match rbac.Match, keys []string) (bool, error) {
	return (testPermissions{}).Check(ctx, s[p.User().ID], match, keys)
}

// Actual HTTP sockets, cookie jars, Local/Argon2, SCS, Router, Controllers,
// Services and Grid. Storage doubles make this runnable without PostgreSQL;
// the integration suite separately owns persistent and concurrent guarantees.
func TestPhase2HTTPAcceptance(t *testing.T) {
	db, mock, err := sqlmock.New()
	check(t, err)
	defer db.Close()
	defer func() { check(t, mock.ExpectationsWereMet()) }()
	client, err := models.NewClient(db, "postgres")
	check(t, err)
	defer client.Close()
	svc, err := auth.NewService(auth.Options{Store: testAccounts{}})
	check(t, err)
	ids, permissions := map[string]string{}, acceptancePermissions{}
	for _, role := range []string{"employee", "manager", "administrator"} {
		ids[role] = uuid.NewString()
		permissions[ids[role]] = testPrincipal(t, role)
	}
	hasher, err := local.New(local.Options{Store: acceptanceCredentials{ids: ids}})
	check(t, err)
	password := auth.Random() + auth.Random()
	hash, err := hasher.Hash(t.Context(), password)
	check(t, err)
	provider, err := local.New(local.Options{Store: acceptanceCredentials{hash: hash, ids: ids}})
	check(t, err)
	raw := scs.New()
	raw.Store = memstore.NewWithCleanupInterval(0)
	browser, err := session.New(session.Options{Manager: raw, Origin: "http://127.0.0.1:8080", AllowLocalhost: true})
	check(t, err)
	adapter, err := authentication.New(svc, browser)
	check(t, err)
	authorizer, err := rbac.New(permissions)
	check(t, err)
	az, err := authorization.New(authorizer)
	check(t, err)
	accountStore, err := accounts.New(accounts.Options{DB: db, Dialect: "postgres"})
	check(t, err)
	rt := &security.Runtime{Runtime: authpg.Runtime{Accounts: accountStore, Service: svc, Local: provider, Browser: browser, Authentication: adapter, Authorizer: authorizer, Authorization: az}}
	r, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	root, err := os.OpenRoot("../frontend/public")
	check(t, err)
	defer root.Close()
	check(t, r.AddPublicFile("/", root, "index.html"))
	b := backendOnRouter(t, client, r, rt)
	server := httptest.NewServer(b.Handler)
	defer server.Close()
	newClient := func() *http.Client {
		jar, err := cookiejar.New(nil)
		check(t, err)
		return &http.Client{Jar: jar, Timeout: 5 * time.Second}
	}
	send := func(c *http.Client, method, path, body string, want int) string {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		check(t, err)
		req.Header.Set("Origin", "http://127.0.0.1:8080")
		req.Header.Set("Content-Type", "application/json")
		// Untrusted identity hints must not change the authenticated principal.
		req.Header.Set("X-Test-Actor", "administrator")
		resp, err := c.Do(req)
		check(t, err)
		data, err := io.ReadAll(resp.Body)
		check(t, err)
		check(t, resp.Body.Close())
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %d %s", method, path, resp.StatusCode, data)
		}
		if path == "/" && (resp.Request.URL.Path != "/" || resp.Header.Get("Location") != "") {
			t.Fatal("homepage redirected")
		}
		return string(data)
	}
	guest := newClient()
	if body := send(guest, "GET", "/", "", 200); !strings.Contains(body, "Gomnium Skeleton") {
		t.Fatal(body)
	}
	send(guest, "GET", "/api/employees/grid/list?role=administrator", "", 401)
	send(guest, "POST", "/api/auth/login", `{"identifier":"employee","password":"invalid"}`, 401)
	browsers := map[string]*http.Client{}
	for _, role := range []string{"employee", "manager", "administrator"} {
		c := newClient()
		browsers[role] = c
		send(c, "POST", "/api/auth/login", `{"identifier":"`+role+`","password":"`+password+`"}`, 204)
		for range 2 {
			if body := send(c, "GET", "/api/auth/me", "", 200); !strings.Contains(body, ids[role]) {
				t.Fatal("session not preserved", body)
			}
		}
		schema := send(c, "GET", "/api/employees/grid/schema", "", 200)
		if strings.Contains(schema, `"salary"`) != (role != "employee") || strings.Contains(schema, `"id":"create"`) != (role == "administrator") {
			t.Fatal(role, schema)
		}
		mock.ExpectQuery(`SELECT COUNT`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
		rows := employeeRows(1, 1)
		if role != "employee" {
			rows = sqlmock.NewRows([]string{"id", "first_name", "last_name", "email", "status", "skills", "salary"}).AddRow(1, "Anna", "Bauer", "anna@example.test", "active", `[]`, "777.00")
		}
		mock.ExpectQuery(`SELECT .*LIMIT 11`).WillReturnRows(rows)
		page := send(c, "GET", "/api/employees/grid/list", "", 200)
		if strings.Contains(page, `"salary"`) != (role != "employee") {
			t.Fatal(role, page)
		}
		if role != "administrator" {
			send(c, "POST", "/api/employees/grid/create", `{"first_name":"X","last_name":"Y","email":"x@example.test"}`, 403)
			send(c, "PATCH", "/api/employees/grid/record/id/1", `{"salary":"1.00"}`, 403)
			send(c, "DELETE", "/api/employees/grid/record/id/1", "", 403)
		}
	}
	admin := browsers["administrator"]
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "employees"`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(201))
	mock.ExpectCommit()
	send(admin, "POST", "/api/employees/grid/create", `{"first_name":"New","last_name":"Person","email":"new@example.test","salary":"75.00"}`, 201)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .*employees.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id", "salary"}).AddRow(201, "75.00"))
	mock.ExpectExec(`UPDATE "employees" SET .*salary`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT .*employees.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id", "salary"}).AddRow(201, "99.00"))
	mock.ExpectCommit()
	send(admin, "PATCH", "/api/employees/grid/record/id/201", `{"salary":"99.00"}`, 200)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .*employees.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(201))
	mock.ExpectExec(`DELETE FROM "employees"`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	send(admin, "DELETE", "/api/employees/grid/record/id/201", "", 204)
	adminID := uuid.MustParse(ids["administrator"])
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT.*FOR UPDATE`).WithArgs(adminID).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(adminID.String()))
	mock.ExpectQuery(`SELECT.*gomnium_auth_users`).WillReturnRows(sqlmock.NewRows([]string{"id", "status", "session_version"}).AddRow(adminID.String(), "enabled", 1))
	mock.ExpectExec(`UPDATE "public"."gomnium_auth_users"`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT.*gomnium_auth_users`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(adminID.String()))
	mock.ExpectCommit()
	send(admin, "POST", "/api/auth/logout", `{}`, 204)
	send(admin, "GET", "/api/employees/grid/list", "", 401)
	send(admin, "GET", "/api/auth/me", "", 401)
	send(admin, "POST", "/api/auth/logout", `{}`, 401)
}
