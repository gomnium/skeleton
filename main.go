package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/config/koanf"
	"github.com/gomnium/gomnium/database/migrate"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/server"
	"github.com/gomnium/plugin-monitor/backend"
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
	app, err = server.New(server.Options{Config: cfg, Middleware: []router.Middleware{func(next http.Handler) http.Handler {
		return securityRuntime.Browser.Middleware(next)
	}}, Checks: []server.Check{func(check context.Context) error {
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
	securityRuntime, err = security.New(db, origin, cfg.App.Environment == "development")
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
	if err = register(app, client, securityRuntime, cfg); err != nil {
		return err
	}
	return app.Run(ctx) // Native SIGINT/SIGTERM, request drain and owned cleanup.
}

func register(app *server.Server, client *models.Client, securityRuntime *security.Runtime, cfg server.Config) error {
	if securityRuntime == nil {
		return errors.New("authentication required")
	}
	if err := app.Router().Use(securityRuntime.Authentication.Middleware); err != nil {
		return err
	}
	if err := app.Router().SetGuard(securityRuntime.Authentication); err != nil {
		return err
	}
	apps, err := application.New(cfg.Plugins,
		directory.Plugin(app, client, securityRuntime, cfg.Grid.PageSize),
		projects.Plugin(app, client, securityRuntime, cfg.Grid.PageSize),
		monitor.Plugin(app, cfg, securityRuntime.Authorization.Require(monitor.ReadPermission)),
	)
	if err != nil {
		return err
	}
	if err := approuter.Auth(app.Router(), &appcontroller.AuthController{Security: securityRuntime, Applications: apps}); err != nil {
		return err
	}
	if err := registerLocalDemo(app.Router(), cfg); err != nil {
		return err
	}
	return apps.Mount()
}

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
