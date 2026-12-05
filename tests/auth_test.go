package tests

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"
	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/local"
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	authpg "github.com/gomnium/gomnium/auth/postgres"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/auth/session"
	accounts "github.com/gomnium/gomnium/auth/store/orm"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/router/stdlib"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/google/uuid"
)

type testCredentials struct{ hash string }

func (c testCredentials) Credential(_ context.Context, id string) (auth.User, string, error) {
	if id != "employee" && id != "employee@example.test" {
		return auth.User{}, "", auth.ErrUnknownIdentity
	}
	return auth.User{ID: "employee"}, c.hash, nil
}

func TestLocalLoginSessionAndPrincipalPropagation(t *testing.T) {
	// Real Local/Argon2, SCS, Service, Controller, Router and Grid. Only storage is a
	// test double here; persistent implementations run in the tagged suite.
	b, _ := mockBackend(t)
	svc, err := auth.NewService(auth.Options{Store: testAccounts{}})
	check(t, err)
	hasher, err := local.New(local.Options{Store: testCredentials{}})
	check(t, err)
	password := auth.Random() + auth.Random()
	hash, err := hasher.Hash(t.Context(), password)
	check(t, err)
	passwords, err := local.New(local.Options{Store: testCredentials{hash}})
	check(t, err)
	raw := scs.New()
	raw.Store = memstore.NewWithCleanupInterval(0)
	browser, err := session.New(session.Options{Manager: raw, Origin: "http://127.0.0.1:8080", AllowLocalhost: true})
	check(t, err)
	adapter, err := authentication.New(svc, browser)
	check(t, err)
	az, err := rbac.New(testPermissions{})
	check(t, err)
	rt := &security.Runtime{Runtime: authpg.Runtime{Service: svc, Local: passwords, Browser: browser, Authentication: adapter, Authorizer: az}}
	r, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	check(t, r.Use(adapter.Middleware))
	check(t, r.SetGuard(adapter))
	check(t, security.RegisterRoutes(r, &security.AuthController{Security: rt}))
	check(t, r.AddSecureRoute("GET", "/schema", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := authentication.From(r)
		if !ok || p.User().ID != "employee" {
			t.Error("principal lost")
		}
		schema, e := b.Employees.Schema(r.Context(), p)
		check(t, e)
		if len(schema.Fields) == 0 {
			t.Error("empty schema")
		}
		w.WriteHeader(204)
	}), router.RouteOptions{}))
	check(t, r.AddSecureRoute("POST", "/test-session-logout", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		check(t, browser.Logout(r.Context()))
		w.WriteHeader(204)
	}), router.RouteOptions{}))
	compiled, err := r.Finalize()
	check(t, err)
	handler := browser.Middleware(compiled)
	call := func(method, path, body, origin string, cookie *http.Cookie) *httptest.ResponseRecorder {
		q := httptest.NewRequest(method, path, strings.NewReader(body))
		q.Header.Set("Content-Type", "application/json")
		if origin != "" {
			q.Header.Set("Origin", origin)
		}
		if cookie != nil {
			q.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, q)
		return w
	}
	for _, body := range []string{`{"identifier":"employee","password":"incorrect"}`, `{"identifier":"missing","password":"incorrect"}`} {
		w := call("POST", "/api/auth/login", body, "http://127.0.0.1:8080", nil)
		if w.Code != 401 || !strings.Contains(w.Body.String(), "invalid_credentials") {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if w := call("GET", "/schema", "", "", nil); w.Code != 401 {
		t.Fatal(w.Code)
	}
	for _, origin := range []string{"", "https://evil.example", "http://localhost:8080"} {
		if w := call("POST", "/api/auth/login", `{}`, origin, nil); w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
	w := call("POST", "/api/auth/login", `{"identifier":"employee@example.test","password":"`+password+`"}`, "http://127.0.0.1:8080", nil)
	if w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatal("unsafe cookie")
	}
	cookie := cookies[0]
	if w = call("GET", "/schema", "", "", cookie); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = call("GET", "/api/auth/me", "", "", cookie); w.Code != 200 || !strings.Contains(w.Body.String(), "employees:read") || strings.Contains(w.Body.String(), "salary") {
		t.Fatal(w.Code, w.Body.String())
	}
	invalid := *cookie
	invalid.Value = auth.Random()
	if w = call("GET", "/schema", "", "", &invalid); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w = call("POST", "/test-session-logout", `{}`, "http://127.0.0.1:8080", cookie); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w = call("GET", "/schema", "", "", cookie); w.Code != 401 {
		t.Fatal("logout accepted old session", w.Code)
	}
	// Expiry is delegated to SCS, including its configured maximum lifetime.
	shortRaw := scs.New()
	shortRaw.Store = memstore.NewWithCleanupInterval(0)
	short, err := session.New(session.Options{Manager: shortRaw, Origin: "http://127.0.0.1:8080", AllowLocalhost: true, Lifetime: time.Nanosecond})
	check(t, err)
	p := testPrincipal(t, "employee")
	shortHandler := short.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { check(t, short.Establish(r.Context(), p)) }))
	recorder := httptest.NewRecorder()
	shortHandler.ServeHTTP(recorder, httptest.NewRequest("GET", "/", nil))
	expired := recorder.Result().Cookies()[0]
	checkHandler := short.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := short.Read(r); err == nil {
			t.Error("expired session resumed")
		}
	}))
	q := httptest.NewRequest("GET", "/", nil)
	q.AddCookie(expired)
	checkHandler.ServeHTTP(httptest.NewRecorder(), q)
}

type logoutStore struct {
	scs.Store
	failDelete             bool
	deletes, commits       int
	lastDelete, lastCommit string
}

func (s *logoutStore) Delete(token string) error {
	s.deletes++
	s.lastDelete = token
	if s.failDelete {
		return errors.New("private session token secret")
	}
	return s.Store.Delete(token)
}
func (s *logoutStore) Commit(token string, data []byte, expiry time.Time) error {
	s.commits++
	s.lastCommit = token
	return s.Store.Commit(token, data, expiry)
}

func TestLogoutControllerAttemptsBothInvalidations(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		revokeFail, browserFail bool
	}{
		{"success", false, false}, {"revocation failure", true, false},
		{"browser failure", false, true}, {"both failures", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			check(t, err)
			defer db.Close()
			store, err := accounts.New(accounts.Options{DB: db, Dialect: "postgres"})
			check(t, err)
			raw := scs.New()
			storage := &logoutStore{Store: memstore.NewWithCleanupInterval(0)}
			raw.Store = storage
			browser, err := session.New(session.Options{Manager: raw, Origin: "http://127.0.0.1:8080", AllowLocalhost: true})
			check(t, err)
			svc, err := auth.NewService(auth.Options{Store: testAccounts{}})
			check(t, err)
			adapter, err := authentication.New(svc, browser)
			check(t, err)
			uid := uuid.New()
			p := testPrincipal(t, uid.String())
			r, err := router.New("stdlib", stdlib.Options{})
			check(t, err)
			check(t, r.Use(adapter.Middleware))
			check(t, r.SetGuard(adapter))
			check(t, security.RegisterRoutes(r, &security.AuthController{Security: &security.Runtime{Runtime: authpg.Runtime{Accounts: store, Browser: browser}}}))
			check(t, r.GET("/test-establish", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				check(t, browser.Establish(r.Context(), p))
				w.WriteHeader(204)
			})))
			compiled, err := r.Finalize()
			check(t, err)
			handler := browser.Middleware(compiled)
			established := httptest.NewRecorder()
			handler.ServeHTTP(established, httptest.NewRequest("GET", "/test-establish", nil))
			cookie := established.Result().Cookies()[0]
			if tc.revokeFail {
				mock.ExpectBegin().WillReturnError(errors.New("private database failure"))
			} else {
				mock.ExpectBegin()
				mock.ExpectQuery(`SELECT.*FOR UPDATE`).WithArgs(uid).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uid.String()))
				mock.ExpectQuery(`SELECT.*gomnium_auth_users`).WillReturnRows(sqlmock.NewRows([]string{"id", "status", "session_version"}).AddRow(uid.String(), "enabled", 1))
				mock.ExpectExec(`UPDATE "public"."gomnium_auth_users"`).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectQuery(`SELECT.*gomnium_auth_users`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uid.String()))
				mock.ExpectCommit()
			}
			storage.failDelete = tc.browserFail
			storage.deletes, storage.commits = 0, 0
			request := httptest.NewRequest("POST", "/api/auth/logout", nil)
			request.Header.Set("Origin", "http://127.0.0.1:8080")
			request.AddCookie(cookie)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			expected := 204
			if tc.revokeFail || tc.browserFail {
				expected = 503
			}
			if response.Code != expected || strings.Contains(response.Body.String(), "private") || response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal(response.Code, response.Body.String())
			}
			if storage.deletes != 1 || !tc.browserFail && storage.commits != 0 || tc.browserFail && (storage.commits != 1 || storage.lastDelete != storage.lastCommit) {
				t.Fatal("logout skipped cleanup or created a session", storage.deletes, storage.commits)
			}
			if !tc.browserFail {
				cookies := response.Result().Cookies()
				if len(cookies) != 1 || cookies[0].MaxAge != -1 || !cookies[0].HttpOnly || cookies[0].Path != "/" || cookies[0].SameSite != http.SameSiteLaxMode {
					t.Fatal("logout did not expire secure browser cookie", cookies)
				}
				protected := httptest.NewRequest("GET", "/api/auth/me", nil)
				protected.AddCookie(cookie)
				denied := httptest.NewRecorder()
				handler.ServeHTTP(denied, protected)
				if denied.Code != 401 {
					t.Fatal("old cookie granted protected access", denied.Code)
				}
				response = httptest.NewRecorder()
				handler.ServeHTTP(response, request)
				if response.Code != 401 {
					t.Fatal("logged-out token accepted", response.Code)
				}
			}
			check(t, mock.ExpectationsWereMet())
		})
	}
}

func TestLogoutWithoutValidAuthenticationClearsLocalState(t *testing.T) {
	for _, token := range []string{"absent", "invalid", "expired"} {
		t.Run(token, func(t *testing.T) {
			storage := &logoutStore{Store: memstore.NewWithCleanupInterval(0)}
			raw := scs.New()
			raw.Store = storage
			browser, err := session.New(session.Options{Manager: raw, Origin: "https://example.test", Lifetime: time.Nanosecond})
			check(t, err)
			svc, err := auth.NewService(auth.Options{Store: testAccounts{}})
			check(t, err)
			adapter, err := authentication.New(svc, browser)
			check(t, err)
			r, err := router.New("stdlib", stdlib.Options{})
			check(t, err)
			check(t, r.Use(adapter.Middleware))
			check(t, r.SetGuard(adapter))
			// Accounts is deliberately nil: an invalid principal must never revoke one.
			check(t, security.RegisterRoutes(r, &security.AuthController{Security: &security.Runtime{Runtime: authpg.Runtime{Browser: browser}}}))
			compiled, err := r.Finalize()
			check(t, err)
			h := browser.Middleware(compiled)
			var cookie *http.Cookie
			if token == "invalid" {
				cookie = &http.Cookie{Name: "__Host-gomnium", Value: auth.Random()}
			}
			if token == "expired" {
				p := testPrincipal(t, "employee")
				establish := browser.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { check(t, browser.Establish(r.Context(), p)) }))
				w := httptest.NewRecorder()
				establish.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
				cookie = w.Result().Cookies()[0]
			}
			storage.commits = 0
			for range 2 {
				req := httptest.NewRequest("POST", "/api/auth/logout", nil)
				req.Header.Set("Origin", "https://example.test")
				if cookie != nil {
					req.AddCookie(cookie)
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, req)
				if w.Code != 401 || storage.commits != 0 {
					t.Fatal("invalid logout claimed success or created session", w.Code, storage.commits)
				}
				cookies := w.Result().Cookies()
				if len(cookies) != 1 || cookies[0].MaxAge != -1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].Path != "/" || cookies[0].Domain != "" || cookies[0].SameSite != http.SameSiteLaxMode {
					t.Fatal(cookies)
				}
			}
		})
	}
}
