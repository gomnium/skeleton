package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gomnium/gomnium/config/koanf"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/server"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/models"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestConfiguration(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://dev:private_value@localhost/example?sslmode=disable")
	cfg, err := loadConfig("config/config.json")
	must(t, err)
	if cfg.App.Name != "Gomnium Skeleton" || cfg.Server.ShutdownTimeout != 3*time.Second || cfg.Database.Connections["main"].Options["url"] != os.Getenv("DATABASE_URL") {
		t.Fatal("incorrect configuration or environment binding")
	}
	_, err = loadConfig(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil {
		t.Fatal("missing config accepted")
	}
	for _, data := range []string{`{`, `{"server":{"port":70000}}`, `{"server":{"shutdown_timeout":"oops"}}`, `{"unknown":true}`} {
		path := filepath.Join(t.TempDir(), "config.json")
		must(t, os.WriteFile(path, []byte(data), 0600))
		_, err = loadConfig(path)
		if err == nil {
			t.Fatalf("invalid config accepted: %s", data)
		}
	}
}

func TestApplicationDatabaseFailureAndCommands(t *testing.T) {
	// Cancel before initialization; no developer database is contacted.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := run(ctx, nil)
	if err == nil {
		t.Fatal("canceled initialization succeeded")
	}
	if strings.Contains(err.Error(), "postgres://") {
		t.Fatal("credentials in startup error")
	}
	if err := run(context.Background(), []string{"unknown"}); err == nil {
		t.Fatal("unknown command accepted")
	}
	t.Setenv("GOMNIUM_APP__ENVIRONMENT", "production")
	if err := run(context.Background(), []string{"seed"}); err == nil || !strings.Contains(err.Error(), "development") {
		t.Fatal(err)
	}
}

func TestDatabaseReadinessFailureIsSafe(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	must(t, err)
	defer db.Close()
	cfg, err := loadConfig("config/config.json")
	must(t, err)
	cfg.Database.Connections = nil
	var banner bytes.Buffer
	useTestAssets(t, &cfg)
	app, err := server.New(server.Options{Config: cfg, Databases: map[string]server.DatabaseResource{"main": {DB: db}}, Output: &banner, LogOutput: io.Discard})
	must(t, err)
	mock.ExpectPing().WillReturnError(errors.New("postgres://private:secret@localhost/private"))
	err = app.Init(t.Context())
	if err == nil || strings.Contains(err.Error(), "secret") || banner.Len() != 0 || app.Ready(t.Context()) {
		t.Fatal("unsafe readiness failure", err)
	}
	must(t, app.Shutdown(t.Context()))
	must(t, mock.ExpectationsWereMet())
}

func TestComposedServerHTTPAndShutdown(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	cfg, err := server.Load(koanf.Options{Files: []koanf.File{{Path: "config/config.json"}}})
	must(t, err)
	cfg.Database.Connections = nil
	cfg.Server.Port = 0
	var banner bytes.Buffer
	useTestAssets(t, &cfg)
	app, err := server.New(server.Options{Config: cfg, Databases: map[string]server.DatabaseResource{"main": {DB: db}}, Output: &banner, LogOutput: io.Discard})
	must(t, err)
	t.Cleanup(func() { _ = app.Shutdown(context.Background()) })
	mock.ExpectPing()
	must(t, app.Init(t.Context()))
	cache, err := app.Cache("")
	must(t, err)
	if cache == nil {
		t.Fatal("cache missing")
	}
	client, err := models.NewClient(db, "postgres")
	must(t, err)
	sec, err := security.New(db, "http://127.0.0.1:8080", true)
	must(t, err)
	catalog := translationCatalog(sec, cfg)
	must(t, register(app, client, sec, cfg, &catalog))
	if err := register(app, client, sec, cfg, &catalog); err == nil {
		t.Fatal("duplicate registration accepted")
	}
	h, err := app.Router().Finalize()
	must(t, err)
	if err := app.Router().GET("/late", http.NotFoundHandler()); !errors.Is(err, router.ErrFinalized) {
		t.Fatal(err)
	}
	mock.ExpectPing()
	must(t, app.Start(t.Context()))
	if !strings.Contains(banner.String(), "Gomnium Skeleton") || !strings.Contains(banner.String(), "Built with") || !strings.Contains(strings.ReplaceAll(banner.String(), "\n", ""), app.Address()) {
		t.Fatal(banner.String())
	}
	if !strings.Contains(banner.String(), "[Go]---[API]") {
		t.Fatal("custom startup artwork was not displayed", banner.String())
	}
	for _, tc := range []struct {
		method, path, accept string
		status               int
		contains             string
	}{
		{"GET", "/", "text/html", 200, "Gomnium Skeleton"},
		{"HEAD", "/", "text/html", 200, ""},
		{"GET", "/index.html", "text/html", 200, "/assets/app/main.js"},
		{"GET", "/assets/locales/live/probe.json", "", 200, `"live":true`},
		{"GET", "/assets/style.css", "", 200, "color-scheme"},
		{"GET", "/assets/missing.js", "text/html", 404, ""},
		{"GET", "/employees/42", "text/html", 200, "Gomnium Skeleton"},
		{"GET", "/employees/42", "application/json", 404, ""},
		{"POST", "/employees/42", "text/html", 404, ""},
		{"GET", "/api/missing", "text/html", 404, ""},
		{"GET", "/api/employees/grid/query", "text/html", 405, ""},
		{"DELETE", "/api/employees/grid/record/id/1", "text/html", 403, ""},
		{"GET", "/api/settings/overview", "application/json", 401, ""},
		{"GET", "/api/settings/scheduler", "application/json", 401, ""},
		{"GET", "/health/live", "", 200, "alive"},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("Accept", tc.accept)
		h.ServeHTTP(w, r)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
			t.Fatalf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
	for _, resource := range []string{"employees", "departments", "projects"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/"+resource+"/grid/schema", nil))
		if w.Code != 401 || strings.Contains(w.Body.String(), "salary") {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	for _, tc := range []struct {
		path, body string
		status     int
	}{
		{"/api/employees/grid/record/id/no", "", 400}, {"/api/employees/grid/record/id/0", "", 400},
		{"/api/employees/grid/query", `{"pageSize":11}`, 400},
		{"/api/employees/grid/query", `{"sort":[{"field":"salary","direction":"asc"}]}`, 400},
		{"/api/employees/grid/query", `{"filters":{"field":"status","operator":"eq","value":"deleted"}}`, 400},
		{"/api/employees/grid/query", `{"filters":{"field":"skills","operator":"eq","value":"go"}}`, 400},
		{"/api/employees/grid/query", `{"unknown":true}`, 400},
		{"/api/employees/grid/department_options", `{"unexpected":true}`, 400},
	} {
		method := "POST"
		if tc.body == "" {
			method = "GET"
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(w, r)
		expected := 401
		if method == "POST" {
			expected = 403
		}
		if w.Code != expected {
			t.Fatal(tc.path, w.Code, w.Body.String())
		}
	}
	mock.ExpectPing()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/health/ready", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	must(t, app.Shutdown(t.Context()))
	if app.Ready(t.Context()) || app.State() != server.Stopped {
		t.Fatal(app.State())
	}
	must(t, mock.ExpectationsWereMet())
}

func TestApplicationPluginSelectionsMountOnlyTheirRoutes(t *testing.T) {
	for _, tc := range []struct {
		id      string
		enabled []string
	}{
		{"administration", []string{"administration"}}, {"legacy settings", []string{"settings"}}, {"directory", []string{"directory"}}, {"projects", []string{"projects"}}, {"empty", []string{}}, {"reordered", []string{"administration", "projects", "directory"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			cfg, err := loadConfig("config/config.json")
			must(t, err)
			cfg.Plugins = tc.enabled
			cfg.Database.Connections = nil
			db, _, err := sqlmock.New()
			must(t, err)
			defer db.Close()
			useTestAssets(t, &cfg)
			app, err := server.New(server.Options{Config: cfg, Databases: map[string]server.DatabaseResource{"main": {DB: db}}, Output: io.Discard})
			must(t, err)
			defer app.Shutdown(context.Background())
			must(t, app.Init(t.Context()))
			client, err := models.NewClient(db, "postgres")
			must(t, err)
			sec, err := security.New(db, "http://127.0.0.1:8080", true)
			must(t, err)
			catalog := translationCatalog(sec, cfg)
			must(t, register(app, client, sec, cfg, &catalog))
			handler, err := app.Router().Finalize()
			must(t, err)
			menu, err := app.Router().RouteByName("management.menu")
			must(t, err)
			want := router.Route{Method: "GET", Pattern: "/api/administration/menu", Access: router.Secure}
			if menu.Pattern != want.Pattern || menu.Access != want.Access || menu.EndpointPermission() != want.EndpointPermission() {
				t.Fatalf("unexpected host menu endpoint: %+v", menu)
			}
			if _, err := app.Router().RouteByPattern("POST", "/api/auth/testing"); !errors.Is(err, router.ErrNotFound) {
				t.Fatalf("unexpected login alias: %v", err)
			}
			if tc.id == "reordered" {
				paths := map[string]bool{}
				gridPaths := map[string]bool{}
				for _, route := range app.Router().Routes() {
					if route.EndpointPermission() == "" {
						continue
					}
					path := route.Pattern
					if route.Wildcard != "" {
						path = route.Wildcard
						gridPaths[path] = true
						url := strings.TrimSuffix(path, "{grid...}") + route.Operation
						if strings.Contains(route.Pattern, "{id}") {
							url += "/id/1"
						}
						rec := httptest.NewRecorder()
						handler.ServeHTTP(rec, httptest.NewRequest(route.Method, url, nil))
						if rec.Code != 401 && rec.Code != 403 {
							t.Errorf("uncredentialed %s %s returned %d", route.Method, url, rec.Code)
						}
					}
					paths[path] = true
				}
				for _, action := range []struct{ name, method, oldPath, newPath string }{
					{"accounts.reset_password", "POST", "accounts/{id}/password", "accounts/reset-password/{id}"},
					{"accounts.revoke", "POST", "accounts/{id}/revoke-sessions", "accounts/revoke-sessions/{id}"},
					{"accounts.status", "PATCH", "accounts/{id}/status", "accounts/status/{id}"},
					{"service_accounts.rotate", "POST", "service-accounts/{id}/rotate", "service-accounts/rotate/{id}"},
					{"service_accounts.revoke", "POST", "service-accounts/{id}/revoke", "service-accounts/revoke/{id}"},
				} {
					route, err := app.Router().RouteByName(action.name)
					must(t, err)
					old := router.Route{Method: action.method, Pattern: "/api/administration/" + action.oldPath, Access: router.Secure}
					if route.Wildcard != "" || route.Pattern != "/api/administration/"+action.newPath || route.EndpointPermission() != old.EndpointPermission() {
						t.Errorf("wrong endpoint or grant for %s", action.name)
					}
				}
				if len(gridPaths) != 6 {
					t.Errorf("expected six mounted grid paths, got %v", gridPaths)
				}
				t.Logf("%d distinct secure paths, including %d wildcard grids", len(paths), len(gridPaths))
			}
			for id, path := range map[string]string{"directory": "/api/employees/grid/schema", "projects": "/api/projects/grid/schema", "administration": "/api/settings/overview"} {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
				want := 404
				if slices.Contains(tc.enabled, id) || (id == "administration" && slices.Contains(tc.enabled, "settings")) {
					want = 401
				}
				if rec.Code != want {
					t.Fatalf("%s => %d, want %d", path, rec.Code, want)
				}
			}
		})
	}
}

// Backend tests use the same HTML and static inputs as the build, without
// requiring Node or writing into the developer's live translation catalog.
func useTestAssets(t *testing.T, cfg *server.Config) {
	t.Helper()
	must(t, os.MkdirAll("tmp", 0755))
	root, err := os.MkdirTemp("tmp", "static-")
	must(t, err)
	t.Cleanup(func() { must(t, os.RemoveAll(root)) })
	must(t, os.CopyFS(filepath.Join(root, "frontend/dist"), os.DirFS("frontend/public")))
	must(t, os.MkdirAll(filepath.Join(root, "var/locales"), 0755))
	must(t, os.WriteFile(filepath.Join(root, "var/locales/probe.json"), []byte(`{"live":true}`), 0644))
	for i := range cfg.HTTP.Static {
		mount := &cfg.HTTP.Static[i]
		if mount.Directory != "" {
			mount.Directory = filepath.Join(root, mount.Directory)
		}
		if mount.File != "" {
			mount.File = filepath.Join(root, mount.File)
		}
	}
	cfg.HTTP.SPA.Directory = filepath.Join(root, cfg.HTTP.SPA.Directory)
	cfg.Server.Banner.Logo.File = filepath.Join(root, cfg.Server.Banner.Logo.File)
}
