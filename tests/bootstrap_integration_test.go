//go:build integration || localreview

package tests

import (
	"errors"
	"testing"

	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/router"
	security "github.com/gomnium/skeleton/internal/auth"
)

func TestFirstOperatorAndNoDemoGrants(t *testing.T) {
	db := postgresFixture(t)
	ctx := t.Context()
	plan, err := security.Migrations(db)
	check(t, err)
	_, err = plan.Up(ctx)
	check(t, err)
	check(t, plan.CheckReady(ctx))
	var independent bool
	check(t, db.QueryRowContext(ctx, `SELECT to_regclass('gomnium_field_reviews') IS NOT NULL
        AND to_regclass('gomnium_translation_provider') IS NULL AND to_regclass('gomnium_uptime_checks') IS NULL`).Scan(&independent))
	if !independent {
		t.Fatal("UI storage is still mandatory")
	}
	runtime, err := security.New(db, "https://app.example.test", false)
	check(t, err)
	role := rbac.RoleInput{Key: "operator", Name: "Operator"}
	credentials := auth.Credentials{Identifier: "operator", Password: auth.Random()}
	check(t, runtime.BootstrapLocal(ctx, credentials, role))
	another := auth.Credentials{Identifier: "other", Password: auth.Random()}
	if err := runtime.BootstrapLocal(ctx, another, role); !errors.Is(err, rbac.ErrInitialized) {
		t.Fatal(err)
	}
	if _, _, err := runtime.Accounts.Credential(ctx, "other"); !errors.Is(err, auth.ErrUnknownIdentity) {
		t.Fatal("replay created an account", err)
	}
	actor, err := runtime.Service.Authenticate(ctx, runtime.Local, credentials)
	check(t, err)
	routes := []router.Route{
		{Access: router.Secure, Method: "GET", Pattern: "/api/auth/me"},
		{Access: router.Secure, Method: "GET", Pattern: "/api/administration/roles", Permissions: []string{security.Management}},
		{Access: router.Secure, Method: "PUT", Pattern: "/api/administration/roles/{id}/grant", Permissions: []string{security.Management}},
		{Access: router.Secure, Method: "GET", Pattern: "/api/employees", Permissions: []string{"employees:read"}},
	}
	for range 2 {
		check(t, runtime.PolicyStore.RegisterDefinitions(ctx, nil, "employees:read", "employees.salary:read"))
		check(t, runtime.PolicyStore.RegisterEndpoints(ctx, routes, []string{"GET /api/auth/me"}))
		check(t, runtime.Navigation.SyncPages(ctx, map[string][]application.Page{
			"administration": {{ID: "administration.roles", Title: "Roles", Permission: security.Management}},
		}))
	}
	access := map[string]bool{
		security.Management: true, application.PageGrant("administration", "administration.roles"): true,
		"employees:read": false, "employees.salary:read": false,
	}
	for i, route := range routes {
		access[route.EndpointPermission()] = i < 3
	}
	catalog, err := runtime.PolicyStore.Catalog(ctx, actor)
	check(t, err)
	for _, p := range catalog.Permissions {
		want, ok := access[p.Key]
		if !ok {
			continue
		}
		allowed, err := runtime.Authorizer.Check(ctx, actor, p.Key)
		check(t, err)
		if allowed != want {
			t.Fatalf("%s: got %v, expected %v", p.Key, allowed, want)
		}
		delete(access, p.Key)
	}
	if len(access) > 0 {
		t.Fatal("missing permissions", access)
	}
}
