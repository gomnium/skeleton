package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/gomnium/gomnium/locale"
	_ "github.com/gomnium/gomnium/locale/libretranslate"
	"github.com/gomnium/skeleton/locales"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/config/koanf"
	"github.com/gomnium/gomnium/database/migrate"
	"github.com/gomnium/gomnium/server"
	"github.com/gomnium/plugin-administration/backend"
	appcontroller "github.com/gomnium/skeleton/controller"
	"github.com/gomnium/skeleton/migrations"
	"github.com/gomnium/skeleton/models"
	directory "github.com/gomnium/skeleton/plugins/directory/backend"
	projects "github.com/gomnium/skeleton/plugins/projects/backend"
	approuter "github.com/gomnium/skeleton/router"
	"github.com/gomnium/skeleton/security"
	"github.com/gomnium/skeleton/services"
)

func loadConfig(path string) (server.Config, error) {
	return server.Load(koanf.Options{Files: []koanf.File{{Path: path}}, EnvPrefix: "GOMNIUM_",
		Env: map[string]string{"DATABASE_URL": "database.connections.main.options.url"}})
}

func run(ctx context.Context, args []string) (result error) {
	command := "serve"
	if len(args) == 1 {
		command = args[0]
	}
	if len(args) > 1 || command != "serve" && command != "seed" && command != "migrate" {
		return errors.New("usage: go run . [serve|migrate|seed]")
	}
	cfg, err := loadConfig("config.json")
	if err != nil {
		return fmt.Errorf("configuration: %w", err)
	}
	if command == "seed" && cfg.App.Environment != "development" {
		return errors.New("seed requires development environment")
	}
	var app *server.Server
	var securityRuntime *security.Runtime
	app, err = server.New(server.Options{Config: cfg, Checks: []server.Check{func(check context.Context) error {
		db, e := app.Database("")
		if e != nil {
			return e
		}
		if err := migrations.CheckApplied(check, db); err != nil {
			return err
		}
		return security.CheckReady(check, db)
	}}})
	if err != nil {
		return err
	}
	defer func() {
		stop, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()
		result = errors.Join(result, app.Shutdown(stop))
	}()
	if err = app.Init(ctx); err != nil {
		return err
	}
	db, err := app.Database("")
	if err != nil {
		return err
	}
	if command == "migrate" {
		runner, e := migrations.New(db)
		if e != nil {
			return e
		}
		operation, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		runners, e := security.Migrations(db)
		if e != nil {
			return e
		}
		runners = append([]*migrate.Runner{runner}, runners...)
		versions := []string{}
		for _, r := range runners {
			applied, err := r.Up(operation)
			if err != nil {
				return errors.New("migration failed; verify database migration history")
			}
			versions = append(versions, applied...)
		}
		app.Logger().Info("application migrations applied", "versions", versions)
		return nil
	}
	if err = migrations.CheckApplied(ctx, db); err != nil {
		return errors.New("apply pending migrations with go run . migrate")
	}
	if err = security.CheckReady(ctx, db); err != nil {
		return errors.New("apply pending Auth/RBAC/session migrations with go run . migrate")
	}
	origin := os.Getenv("GOMNIUM_ORIGIN")
	if origin == "" && cfg.App.Environment == "development" {
		origin = "http://127.0.0.1:8080"
	}
	securityRuntime, err = security.NewWithInactivityDefault(db, origin, cfg.App.Environment == "development", cfg.Administration.InactivityDays)
	if err != nil {
		return errors.New("invalid authentication configuration; configure GOMNIUM_ORIGIN")
	}
	client, err := models.NewClient(db, "postgres")
	if err != nil {
		return err
	}
	// The generated client borrows db; Server drains HTTP before closing its pool.
	defer func() { result = errors.Join(result, client.Close()) }()
	if command == "seed" {
		operation, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		if err = securityRuntime.SeedDevelopment(operation, db); err != nil {
			return err
		}
		if err = services.Seed(operation, client); err != nil {
			return errors.New("development seed failed")
		}
		app.Logger().Info("development seed ready", "departments", 8, "employees", 100, "projects", 20)
		return nil
	}
	if err = administration.ImportUptime(ctx, db, cfg.App.Environment == "development"); err != nil {
		return fmt.Errorf("initialize uptime checks: %w", err)
	}
	catalog := translationCatalog(securityRuntime, cfg)
	catalog.ProviderDB = db
	if name := os.Getenv("SKELETON_TRANSLATION_PROVIDER"); name != "" {
		opts := map[string]any{"endpoint": os.Getenv("SKELETON_TRANSLATION_ENDPOINT"), "api_key": os.Getenv("SKELETON_TRANSLATION_API_KEY")}
		catalog.Provider, err = locale.NewProvider(name, opts)
		if err != nil {
			return fmt.Errorf("initialize translation provider: %w", err)
		}
	}
	if err = register(app, client, securityRuntime, cfg, &catalog); err != nil {
		return err
	}
	definitions, err := app.ApplicationPermissionDefinitions()
	if err != nil {
		return err
	}
	if err = securityRuntime.PolicyStore.RegisterDefinitions(ctx, definitions); err != nil {
		return err
	}
	if err = securityRuntime.PolicyStore.RegisterEndpoints(ctx, app.Router().Routes(), []string{
		"GET /api/auth/me", "PUT /api/auth/me/preferences", "GET /api/administration/menu", "GET /api/administration/service-accounts/capabilities",
	}); err != nil {
		return err
	}
	if err = securityRuntime.Navigation.SyncPages(ctx, app.ApplicationPages()); err != nil {
		return fmt.Errorf("register frontend routes: %w", err)
	}
	if err = catalog.Initialize(ctx, app.LocaleDescriptors()); err != nil {
		return fmt.Errorf("initialize translations: %w", err)
	}
	return app.Run(ctx) // Native SIGINT/SIGTERM, request drain and owned cleanup.
}

func translationCatalog(securityRuntime *security.Runtime, cfg server.Config) administration.Translations {
	return administration.Translations{Editor: locale.Editor{Store: securityRuntime.LocaleStore}, Source: locales.Source, Directory: filepath.Join(cfg.HTTP.SPA.Directory, "assets", "locales", "live")}
}

func register(app *server.Server, client *models.Client, securityRuntime *security.Runtime, cfg server.Config, catalog *administration.Translations) error {
	if securityRuntime == nil {
		return errors.New("authentication required")
	}
	if err := app.Router().UseMatched(securityRuntime.Authentication.BrowserOrAPIKeys(securityRuntime.Browser.Middleware, securityRuntime.APIKeys)); err != nil {
		return err
	}
	if err := app.Router().SetGuard(securityRuntime.Authorization.EndpointGuard(securityRuntime.Authentication)); err != nil {
		return err
	}
	// Existing host configurations may still name the former Settings plugin.
	enabled := slices.Clone(cfg.Plugins)
	for i, id := range enabled {
		if id == "settings" {
			enabled[i] = "administration"
		}
	}
	var apps *application.Registry
	var err error
	catalog.Source = func() (locale.State, error) { return locales.WithPlugins(apps.ImportLocales) }
	apps, err = application.New(enabled,
		directory.Plugin(app, client, securityRuntime, cfg.Grid.PageSize),
		projects.Plugin(app, client, securityRuntime, cfg.Grid.PageSize),
		administration.WithManagement(administration.AdministrationWithDatabaseUptime(app, cfg, securityRuntime.Authorizer, security.Management, securityRuntime.Authorization.Require(administration.ReadPermission), securityRuntime.Authorization.Require(security.Management), securityRuntime.AccountAdmin, securityRuntime.AccountGrid, securityRuntime.APIKeys, administration.FieldReviewAttention(app, securityRuntime.Navigation.DB)), app, securityRuntime.PolicyStore, securityRuntime.Navigation, securityRuntime.Authorizer, security.Management, securityRuntime.Authorization.Require(security.Management), *catalog),
	)
	if err != nil {
		return err
	}
	app.SetApplications(apps)
	if err := approuter.Auth(app.Router(), &appcontroller.AuthController{Security: securityRuntime, Applications: apps, PublicDirectory: cfg.HTTP.SPA.Directory}); err != nil {
		return err
	}
	if err := registerLocalDemo(app.Router(), cfg); err != nil {
		return err
	}
	return apps.MountWithRouter(app.Router())
}

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
