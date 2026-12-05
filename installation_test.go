package main

import (
	"io"
	"slices"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/server"
	administration "github.com/gomnium/plugin-administration/backend"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/models"
)

func TestAdministrationOptionality(t *testing.T) {
	for _, plugin := range []string{"", "administration", "settings"} {
		t.Run("directory-"+plugin, func(t *testing.T) {
			cfg, err := loadConfig("config/config.json")
			must(t, err)
			cfg.Database.Connections = nil
			cfg.Plugins = []string{"directory"}
			if plugin != "" {
				cfg.Plugins = append(cfg.Plugins, plugin)
			}
			db, _, err := sqlmock.New()
			must(t, err)
			defer db.Close()
			plan, err := migrationPlan(db, cfg)
			must(t, err)
			histories := 1 + len(security.Histories())
			if plugin != "" {
				histories += len(administration.Histories())
			}
			if len(plan) != histories {
				t.Fatal("unexpected histories", len(plan))
			}
			useTestAssets(t, &cfg)
			app, err := server.New(server.Options{Config: cfg, Databases: map[string]server.DatabaseResource{"main": {DB: db}}, Output: io.Discard})
			must(t, err)
			must(t, app.Init(t.Context()))
			defer app.Shutdown(t.Context())
			client, err := models.NewClient(db, "postgres")
			must(t, err)
			defer client.Close()
			sec, err := security.New(db, "https://app.example.test", false)
			must(t, err)
			catalog := translationCatalog(sec, cfg)
			must(t, register(app, client, sec, cfg, &catalog))
			if plugin != "" {
				for _, spec := range []struct{ method, path string }{{"GET", "/api/administration/roles"}, {"PUT", "/api/administration/roles/{id}/grant"}} {
					route, err := app.Router().RouteByPattern(spec.method, spec.path)
					must(t, err)
					if !slices.Contains(route.Permissions, security.Management) || route.EndpointPermission() == "" {
						t.Fatal("operator cannot initialize", spec.path)
					}
				}
			}
			worker, err := app.Scheduler()
			must(t, err)
			jobs, err := worker.Jobs()
			must(t, err)
			names := map[string]int{}
			for _, job := range jobs {
				names[job.Name]++
			}
			for _, name := range []string{"Inactive accounts", "API usage retention", "Expired sessions"} {
				if names[name] != 1 {
					t.Fatalf("expected one %s, got %d", name, names[name])
				}
			}
			refs := app.PermissionReferences()
			for _, key := range []string{"employees.salary:read", "employees.data:read", "employees:create", "employees.projects:update"} {
				if !slices.Contains(refs, key) {
					t.Fatal("missing permission", key)
				}
			}
			if slices.Contains(refs, application.PageGrant("administration", "administration.navigation")) {
				t.Fatal("page ledger collision")
			}
			if slices.Contains(refs, "accounts:reset-password") != (plugin != "") {
				t.Fatal("unexpected account permissions")
			}
		})
	}
}
