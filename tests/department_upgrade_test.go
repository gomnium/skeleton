//go:build integration || localreview

package tests

import (
	"strings"
	"testing"

	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/migrations"
)

// TestPostgresPersistenceMigrationsAndHTTP covers a fresh install before RBAC
// exists. This case starts from the last version with two department grants.
func TestDepartmentReadUpgrade(t *testing.T) {
	ctx := t.Context()
	db := postgresFixture(t)
	app, err := migrations.New(db)
	check(t, err)
	_, err = app.UpTo(ctx, 3)
	check(t, err)
	services, err := security.Migrations(db)
	check(t, err)
	_, err = services.Up(ctx)
	check(t, err)

	exec := func(stmt string) {
		t.Helper()
		_, err := db.ExecContext(ctx, stmt)
		check(t, err)
	}
	exec(`INSERT INTO gomnium_rbac_permissions (id, key, description) VALUES
		(gen_random_uuid(), 'departments:read', 'Route'),
		(gen_random_uuid(), 'departments.data:read', 'Fields')`)
	exec(`INSERT INTO gomnium_rbac_roles (id, key, name) VALUES
		(gen_random_uuid(), 'fields', 'Fields only'),
		(gen_random_uuid(), 'reader', 'Route only'),
		(gen_random_uuid(), 'both', 'Both grants')`)
	exec(`INSERT INTO gomnium_rbac_role_permissions (id, role_id, permission_id)
		SELECT gen_random_uuid(), r.id, p.id
		FROM gomnium_rbac_roles r CROSS JOIN gomnium_rbac_permissions p
		WHERE (p.key = 'departments:read' AND r.key IN ('reader', 'both'))
		   OR (p.key = 'departments.data:read' AND r.key IN ('fields', 'both'))`)
	grants := func() string {
		t.Helper()
		var pairs string
		check(t, db.QueryRowContext(ctx, `SELECT string_agg(r.key || '=' || p.key, ',' ORDER BY r.key, p.key)
			FROM gomnium_rbac_role_permissions rp
			JOIN gomnium_rbac_roles r ON r.id = rp.role_id
			JOIN gomnium_rbac_permissions p ON p.id = rp.permission_id`).Scan(&pairs))
		return pairs
	}
	before := grants()
	if _, err := app.UpTo(ctx, 4); err == nil || !strings.Contains(err.Error(), "Review role reader") {
		t.Fatalf("expected the route-only role to block the upgrade, got %v", err)
	}
	version, err := app.GetDBVersion(ctx)
	check(t, err)
	if version != 3 || grants() != before {
		t.Fatal("rejected upgrade changed the ledger or role grants")
	}

	// Supply the missing grant by inheritance, leaving the parent data-only.
	exec(`UPDATE gomnium_rbac_roles
		SET parent_id = (SELECT id FROM gomnium_rbac_roles WHERE key = 'fields')
		WHERE key = 'reader'`)
	applied, err := app.UpTo(ctx, 4)
	check(t, err)
	if len(applied) != 1 || applied[0] != "00004" || grants() != before {
		t.Fatal("upgrade must preserve direct grants, including the data-only role", applied)
	}
	var description string
	check(t, db.QueryRowContext(ctx, `SELECT description FROM gomnium_rbac_permissions
		WHERE key = 'departments.data:read'`).Scan(&description))
	if !strings.Contains(description, "Retired") {
		t.Fatal("old permission not marked retired", description)
	}
}
