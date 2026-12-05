//go:build integration || localreview

package tests

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	navigation "github.com/gomnium/gomnium/application/navigation/postgres"
	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/apikey"
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/locale"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/router/stdlib"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/locales"
	"github.com/google/uuid"
)

func TestPostgresAPIKeys(t *testing.T) {
	ctx := t.Context()
	db := postgresFixture(t)
	runners, err := security.Migrations(db)
	check(t, err)
	for _, runner := range runners {
		_, err = runner.Up(ctx)
		check(t, err)
	}
	rt, err := security.NewWithInactivityDefault(db, "https://app.example", true, 30)
	check(t, err)
	passwords := map[string]string{}
	for _, role := range []string{"employee", "manager", "administrator"} {
		passwords[role] = auth.Random() + auth.Random()
		t.Setenv("GOMNIUM_DEMO_"+strings.ToUpper(role)+"_PASSWORD", passwords[role])
		t.Setenv("GOMNIUM_DEMO_"+strings.ToUpper(role)+"_LOGIN", role)
	}
	check(t, rt.SeedDevelopment(ctx))
	admin, err := rt.Service.Authenticate(ctx, rt.Local, auth.Credentials{Identifier: "administrator", Password: passwords["administrator"]})
	check(t, err)
	employee, err := rt.Service.Authenticate(ctx, rt.Local, auth.Credentials{Identifier: "employee", Password: passwords["employee"]})
	check(t, err)
	newPassword := auth.Random() + auth.Random()
	if err := rt.AccountAdmin.CreateLocal(ctx, employee, "review-account", newPassword); !errors.Is(err, rbac.ErrDenied) {
		t.Fatal("employee may provision a user", err)
	}
	check(t, rt.AccountAdmin.CreateLocal(ctx, admin, "review-account", newPassword))
	_, err = rt.Service.Authenticate(ctx, rt.Local, auth.Credentials{Identifier: "review-account", Password: newPassword})
	check(t, err)
	if err := rt.AccountAdmin.CreateLocal(ctx, admin, "review-account", newPassword); !errors.Is(err, auth.ErrConflict) {
		t.Fatal("duplicate account", err)
	}
	editor := locale.Editor{Store: rt.LocaleStore}
	source, err := locales.Source()
	check(t, err)
	check(t, editor.Sync(ctx, source))
	check(t, editor.Add(ctx, "de-AT", "Deutsch (Österreich)"))
	view, err := editor.View(ctx, "de-AT")
	check(t, err)
	check(t, editor.Save(ctx, admin.User().ID, view.Version, "de-AT", "admin.create", locale.Forms{Other: "Benutzer anlegen"}))
	check(t, editor.Sync(ctx, source))
	saved, err := rt.LocaleStore.Load(ctx)
	check(t, err)
	snap, err := locale.NewSnapshot(saved)
	check(t, err)
	catalogAT, err := snap.Export("de-AT")
	check(t, err)
	if catalogAT.Messages["admin.create"].Other != "Benutzer anlegen" {
		t.Fatal("edited translation missing after sync")
	}
	policy, err := rt.AccountAdmin.Inactivity(ctx, admin)
	check(t, err)
	if policy.Days != 30 || policy.Overridden {
		t.Fatal("missing configured inactivity default")
	}
	check(t, rt.AccountAdmin.SetInactivity(ctx, admin, 0))
	policy, err = rt.AccountAdmin.Inactivity(ctx, admin)
	check(t, err)
	if policy.Days != 0 || !policy.Overridden {
		t.Fatal("explicitly disabled policy must override default")
	}
	check(t, rt.AccountAdmin.ResetInactivity(ctx, admin))
	policy, err = rt.AccountAdmin.Inactivity(ctx, admin)
	check(t, err)
	if policy.Days != 30 || policy.Overridden {
		t.Fatal("failed to restore configured inactivity default")
	}
	check(t, rt.AccountAdmin.EnforceInactivity(ctx))
	// The review database also exercises the navigation migration and policy catalog.
	catalog, err := rt.PolicyStore.Catalog(ctx, admin)
	check(t, err)
	if len(catalog.Roles) < 3 || len(catalog.Permissions) == 0 {
		t.Fatal("administrative role catalog is incomplete")
	}
	if _, err = rt.PolicyStore.Catalog(ctx, employee); !errors.Is(err, rbac.ErrDenied) {
		t.Fatal("employee may inspect the management catalog")
	}
	check(t, rt.Navigation.Save(ctx, navigation.Entry{Title: "Manage roles", Target: "administration/administration.roles", Permission: security.Management}))
	entries, err := rt.Navigation.Visible(ctx, employee, rt.Authorizer)
	check(t, err)
	if len(entries) != 0 {
		t.Fatal("restricted shortcut visible to employee")
	}
	entries, err = rt.Navigation.Visible(ctx, admin, rt.Authorizer)
	check(t, err)
	if len(entries) != 1 {
		t.Fatal("administrator shortcut missing")
	}
	check(t, rt.Navigation.Remove(ctx, entries[0].ID))
	var role uuid.UUID
	check(t, db.QueryRowContext(ctx, "SELECT id FROM public.gomnium_rbac_roles WHERE key='employee'").Scan(&role))
	create := apikey.Create{Name: "Inventory import", RoleID: role, Limits: apikey.Limits{PerMinute: 3}, NeverExpires: true}
	if _, err = rt.APIKeys.Create(ctx, employee, create); !errors.Is(err, rbac.ErrDenied) {
		t.Fatal("employee may issue a key")
	}
	issued, err := rt.APIKeys.Create(ctx, admin, create)
	check(t, err)
	if _, err = rt.APIKeys.Report(ctx, employee, issued.ID); !errors.Is(err, rbac.ErrDenied) {
		t.Fatal("employee may view key activity")
	}
	r, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	check(t, r.SetGuard(rt.Authentication))
	check(t, r.UseMatched(rt.Authentication.BrowserOrAPIKeys(rt.Browser.Middleware, rt.APIKeys)))
	business, err := r.SecureGroup("/api", router.GroupOptions{Tags: []string{authentication.APIKeyAccess}})
	check(t, err)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	check(t, business.GET("/items/{id}", ok, router.RouteOptions{Name: "items.read", Middleware: []router.Middleware{rt.Authorization.Require("employees:read")}}))
	check(t, business.POST("/items", ok, router.RouteOptions{Name: "items.create", Middleware: []router.Middleware{rt.Authorization.Require("employees:create")}}))
	check(t, r.Handle("GET", "/account", ok, router.RouteOptions{Access: router.Secure}))
	h, err := r.Finalize()
	check(t, err)
	call := func(token, method, path string) (int, string) {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Header().Get("Retry-After")
	}
	assertStatus := func(token, method, path string, want int) {
		t.Helper()
		code, _ := call(token, method, path)
		if code != want {
			t.Fatalf("%s %s returned %d, want %d", method, path, code, want)
		}
	}
	assertStatus(issued.Token, "GET", "/account", 401)
	assertStatus(issued.Token, "POST", "/api/items", 403)
	// Give concurrent requests a full minute of headroom even near a UTC boundary.
	if delay := time.Until(time.Now().Truncate(time.Minute).Add(time.Minute)); delay < 5*time.Second {
		select {
		case <-time.After(delay + 10*time.Millisecond):
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	_, err = db.ExecContext(ctx, "UPDATE public.gomnium_auth_api_accounts SET used=0,window_start=NULL WHERE user_id=$1", issued.ID)
	check(t, err)
	const n = 10
	type response struct {
		code  int
		retry string
	}
	done := make(chan response, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, retry := call(issued.Token, "GET", "/api/items/"+strconv.Itoa(i)+"?private=ignored")
			done <- response{code, retry}
		}()
	}
	wg.Wait()
	close(done)
	counts := map[int]int{}
	for result := range done {
		counts[result.code]++
		if result.code == 429 && result.retry == "" {
			t.Fatal("missing retry duration")
		}
	}
	if counts[204] != 3 || counts[429] != 7 {
		t.Fatalf("concurrent limit results %v", counts)
	}
	report, err := rt.APIKeys.Report(ctx, admin, issued.ID)
	check(t, err)
	if report.Account.ExpiresAt != nil {
		t.Fatal("non-expiring key has an expiry")
	}
	if len(report.Endpoints) != 2 || report.Endpoints[0].Pattern != "/api/items/{id}" || report.Endpoints[0].Requests != 10 || report.Endpoints[0].Limited != 7 || report.Account.Used != 3 {
		t.Fatalf("incorrect usage counts %+v", report)
	}
	check(t, rt.APIKeys.Limits(ctx, admin, issued.ID, apikey.Limits{PerMinute: 8}))
	rotated, err := rt.APIKeys.RotateWithExpiry(ctx, admin, issued.ID, 0, true)
	check(t, err)
	assertStatus(issued.Token, "GET", "/api/items/1", 401)
	assertStatus(rotated.Token, "GET", "/api/items/1", 204)
	route, _ := r.RouteByName("items.read")
	record, err := rt.APIKeys.Admit(ctx, rotated.Token, route)
	check(t, err)
	check(t, rt.APIKeys.Revoke(ctx, admin, issued.ID))
	assertStatus(rotated.Token, "GET", "/api/items/1", 401)
	if _, err = rt.Service.Resume(ctx, record); err == nil {
		t.Fatal("revoked receipt resumed")
	}
	expired, err := rt.APIKeys.Rotate(ctx, admin, issued.ID, 7)
	check(t, err)
	_, err = db.ExecContext(ctx, "UPDATE public.gomnium_auth_api_accounts SET expires_at=clock_timestamp()-interval '1 second' WHERE user_id=$1", issued.ID)
	check(t, err)
	assertStatus(expired.Token, "GET", "/api/items/1", 401)
	again, err := rt.APIKeys.Report(ctx, admin, issued.ID)
	check(t, err)
	if again.Account.Status != "expired" {
		t.Fatalf("incorrect status %q", again.Account.Status)
	}
	live, err := rt.APIKeys.Rotate(ctx, admin, issued.ID, 7)
	check(t, err)
	if err := rt.APIKeys.Delete(ctx, employee, issued.ID); !errors.Is(err, rbac.ErrDenied) {
		t.Fatalf("unprivileged delete: %v", err)
	}
	record, err = rt.APIKeys.Admit(ctx, live.Token, route)
	check(t, err)
	check(t, rt.APIKeys.Delete(ctx, admin, issued.ID))
	assertStatus(live.Token, "GET", "/api/items/1", 401)
	if _, err := rt.Service.Resume(ctx, record); err == nil {
		t.Fatal("deleted service account receipt resumed")
	}
	if _, err := rt.APIKeys.Report(ctx, admin, issued.ID); !errors.Is(err, apikey.ErrNotFound) {
		t.Fatalf("deleted account report: %v", err)
	}
	if err := rt.APIKeys.Delete(ctx, admin, issued.ID); !errors.Is(err, apikey.ErrNotFound) {
		t.Fatalf("repeated delete: %v", err)
	}

}

func TestUnnamedEndpointGrants(t *testing.T) {
	ctx := t.Context()
	db := postgresFixture(t)
	runners, err := security.Migrations(db)
	check(t, err)
	for _, runner := range runners {
		_, err = runner.Up(ctx)
		check(t, err)
	}
	rt, err := security.New(db, "https://app.example", true)
	check(t, err)
	passwords := map[string]string{}
	for _, role := range []string{"employee", "manager", "administrator"} {
		passwords[role] = auth.Random() + auth.Random()
		t.Setenv("GOMNIUM_DEMO_"+strings.ToUpper(role)+"_PASSWORD", passwords[role])
		t.Setenv("GOMNIUM_DEMO_"+strings.ToUpper(role)+"_LOGIN", role)
	}
	check(t, rt.SeedDevelopment(ctx))
	login := func(role string) auth.Principal {
		p, e := rt.Service.Authenticate(ctx, rt.Local, auth.Credentials{Identifier: role, Password: passwords[role]})
		check(t, e)
		return p
	}
	admin, employee := login("administrator"), login("employee")
	r, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	check(t, r.UseMatched(rt.Authentication.Middleware))
	check(t, r.SetGuard(rt.Authorization.EndpointGuard(rt.Authentication)))
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	const path = "/api/auth/testing"
	check(t, r.Handle("POST", path, handler, router.RouteOptions{Access: router.Secure}))
	check(t, r.Handle("GET", path, handler, router.RouteOptions{Access: router.Secure}))
	check(t, r.POST("/login", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		check(t, rt.Browser.Establish(r.Context(), employee))
		w.WriteHeader(204)
	})))
	check(t, rt.PolicyStore.RegisterEndpoints(ctx, r.Routes(), nil))
	h, err := r.Finalize()
	check(t, err)
	serve := rt.Browser.Middleware(h)
	request := func(method, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "https://app.example"+path, nil)
		req.Header.Set("Origin", "https://app.example")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		serve.ServeHTTP(w, req)
		return w
	}
	cookie := request("POST", "/login", nil).Result().Cookies()[0]
	expect := func(method string, expected int) {
		t.Helper()
		if w := request(method, path, cookie); w.Code != expected {
			t.Fatalf("%s: got %d want %d", method, w.Code, expected)
		}
	}
	expect("POST", 403)
	inventory, err := rt.PolicyStore.Catalog(ctx, admin)
	check(t, err)
	var roleID, keyID uuid.UUID
	for _, role := range inventory.Roles {
		if role.Key == "employee" {
			roleID = role.ID
		}
	}
	registered, err := r.RouteByPattern("POST", path)
	check(t, err)
	for _, p := range inventory.Permissions {
		if p.Key == registered.EndpointPermission() {
			keyID = p.ID
		}
	}
	check(t, rt.PolicyStore.GrantPermission(ctx, admin, roleID, keyID))
	expect("POST", 204)
	expect("GET", 403)
	check(t, rt.PolicyStore.RevokePermission(ctx, admin, roleID, keyID))
	check(t, rt.PolicyStore.RegisterEndpoints(ctx, r.Routes(), nil))
	expect("POST", 403)
}
