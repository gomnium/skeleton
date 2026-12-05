package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/config/koanf"
	"github.com/gomnium/gomnium/database/migrate"
	"github.com/gomnium/gomnium/locale"
	_ "github.com/gomnium/gomnium/locale/libretranslate"
	"github.com/gomnium/gomnium/server"
	administration "github.com/gomnium/plugin-administration/backend"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/internal/demo"
	"github.com/gomnium/skeleton/models"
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
	if len(args) > 1 || command != "serve" && command != "seed" && command != "migrate" && command != "bootstrap" && command != "encrypt-settings" {
		return errors.New("usage: go run . [serve|migrate|seed|bootstrap|encrypt-settings]")
	}
	cfg, err := loadConfig("config/config.json")
	if err != nil {
		return fmt.Errorf("configuration: %w", err)
	}
	if command == "seed" && cfg.App.Environment != "development" {
		return errors.New("seed requires development environment")
	}
	// Database commands do not depend on a frontend build.
	if command != "serve" {
		cfg.HTTP.Static = nil
		cfg.HTTP.SPA.Enabled = false
		cfg.Server.Banner.Enabled = false
	} else if err := os.MkdirAll(liveCatalogDirectory(cfg), 0755); err != nil {
		return fmt.Errorf("prepare live translations: %w", err)
	}
	var plan migrate.Plan
	app, err := server.New(server.Options{Config: cfg, Checks: []server.Check{
		func(check context.Context) error { return plan.CheckReady(check) },
	}})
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
	plan, err = migrationPlan(db, cfg)
	if err != nil {
		return err
	}
	if command != "serve" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Minute)
		defer cancel()
	}
	if command == "migrate" {
		versions, e := plan.Up(ctx)
		if e != nil {
			return errors.New("migration failed; verify database migration history")
		}
		app.Logger().Info("application migrations applied", "versions", versions)
		return nil
	}
	if err = plan.CheckReady(ctx); err != nil {
		return errors.New("apply pending migrations with go run . migrate")
	}
	if command == "encrypt-settings" {
		if !hasAdministration(cfg) {
			return errors.New("enable administration before encrypting its settings")
		}
		secrets, err := administration.NewSecrets(os.Getenv("SKELETON_ADMINISTRATION_KEY"))
		if err != nil {
			return err
		}
		return administration.EncryptLegacySettings(ctx, db, secrets)
	}
	origin := os.Getenv("GOMNIUM_ORIGIN")
	if origin == "" && cfg.App.Environment == "development" {
		origin = "http://127.0.0.1:8080"
	}
	securityRuntime, err := security.NewWithInactivityDefault(db, origin, cfg.App.Environment == "development", cfg.Administration.InactivityDays)
	if err != nil {
		return errors.New("invalid authentication configuration; configure GOMNIUM_ORIGIN")
	}
	if command == "bootstrap" {
		credentials := auth.Credentials{Identifier: os.Getenv("GOMNIUM_BOOTSTRAP_LOGIN"), Password: os.Getenv("GOMNIUM_BOOTSTRAP_PASSWORD")}
		if credentials.Identifier == "" || credentials.Password == "" {
			return errors.New("bootstrap requires GOMNIUM_BOOTSTRAP_LOGIN and GOMNIUM_BOOTSTRAP_PASSWORD")
		}
		return securityRuntime.BootstrapLocal(ctx, credentials, rbac.RoleInput{Key: "operator", Name: "Operator"})
	}
	client, err := models.NewClient(db, "postgres")
	if err != nil {
		return err
	}
	// The generated client borrows db; Server drains HTTP before closing its pool.
	defer func() { result = errors.Join(result, client.Close()) }()
	if command == "seed" {
		if err = securityRuntime.SeedDevelopment(ctx); err != nil {
			return err
		}
		if err = demo.Seed(ctx, client); err != nil {
			return errors.New("development seed failed")
		}
		app.Logger().Info("development seed ready", "departments", 8, "employees", 100, "projects", 20)
		return nil
	}
	catalog := translationCatalog(securityRuntime, cfg)
	if hasAdministration(cfg) {
		catalog.ProviderDB = db
		catalog.Secrets, err = administration.NewSecrets(os.Getenv("SKELETON_ADMINISTRATION_KEY"))
		if err != nil {
			return err
		}
		if err = administration.ImportUptime(ctx, db, os.Getenv("SKELETON_UPTIME_IMPORT"), catalog.Secrets); err != nil {
			return fmt.Errorf("initialize uptime checks: %w", err)
		}

		if name := os.Getenv("SKELETON_TRANSLATION_PROVIDER"); name != "" {
			opts := map[string]any{"endpoint": os.Getenv("SKELETON_TRANSLATION_ENDPOINT"), "api_key": os.Getenv("SKELETON_TRANSLATION_API_KEY")}
			catalog.Provider, err = locale.NewProvider(name, opts)
			if err != nil {
				return fmt.Errorf("initialize translation provider: %w", err)
			}
		}
	}
	if err = register(app, client, securityRuntime, cfg, &catalog); err != nil {
		return err
	}
	if err = syncAccess(ctx, app, securityRuntime); err != nil {
		return err
	}
	if err = catalog.Catalog().Initialize(ctx, app.LocaleDescriptors()); err != nil {
		return fmt.Errorf("initialize translations: %w", err)
	}
	return app.Run(ctx) // Native SIGINT/SIGTERM, request drain and owned cleanup.
}

func syncAccess(ctx context.Context, app *server.Server, securityRuntime *security.Runtime) error {
	definitions, err := app.ApplicationPermissionDefinitions()
	if err != nil {
		return err
	}
	if err = securityRuntime.PolicyStore.RegisterDefinitions(ctx, definitions, app.PermissionReferences()...); err != nil {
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
	return nil
}

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
