package main

import (
	"database/sql"
	"errors"
	"path/filepath"
	"slices"

	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/database/migrate"
	fieldrules "github.com/gomnium/gomnium/grid/fieldreview/postgres"
	"github.com/gomnium/gomnium/locale"
	"github.com/gomnium/gomnium/server"
	administration "github.com/gomnium/plugin-administration/backend"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/internal/demo"
	"github.com/gomnium/skeleton/locales"
	"github.com/gomnium/skeleton/migrations"
	"github.com/gomnium/skeleton/models"
	"github.com/gomnium/skeleton/modules/directory"
	"github.com/gomnium/skeleton/modules/projects"
)

func liveCatalogDirectory(cfg server.Config) string {
	for _, mount := range cfg.HTTP.Static {
		if mount.Path == "/assets/locales/live/" && mount.Directory != "" {
			return mount.Directory
		}
	}
	return filepath.Join(cfg.HTTP.SPA.Directory, "assets", "locales", "live")
}

func translationCatalog(securityRuntime *security.Runtime, cfg server.Config) administration.Translations {
	return administration.Translations{Editor: locale.Editor{Store: securityRuntime.LocaleStore}, Source: locales.Source, Directory: liveCatalogDirectory(cfg)}
}

func enabledPlugins(cfg server.Config) []string {
	// Existing host configurations may still name the former Settings plugin.
	enabled := slices.Clone(cfg.Plugins)
	for i, id := range enabled {
		if id == "settings" {
			enabled[i] = "administration"
		}
	}
	return enabled
}
func hasAdministration(cfg server.Config) bool {
	return slices.Contains(enabledPlugins(cfg), "administration")
}
func migrationPlan(db *sql.DB, cfg server.Config) (migrate.Plan, error) {
	histories := append([]migrate.Factory{migrations.New}, security.Histories()...)
	if hasAdministration(cfg) {
		histories = append(histories, administration.Histories()...)
	}
	return migrate.NewPlan(db, histories...)
}

func register(app *server.Server, client *models.Client, securityRuntime *security.Runtime, cfg server.Config, catalog *administration.Translations) error {
	if securityRuntime == nil || catalog == nil || securityRuntime.Navigation.DB == nil {
		return errors.New("missing application services")
	}
	if err := securityRuntime.Protect(app.Router()); err != nil {
		return err
	}
	app.SetFieldRequirements(fieldrules.Resolver(securityRuntime.Navigation.DB))
	if cfg.Scheduler.Enabled {
		if err := securityRuntime.RegisterMaintenance(app.RegisterJob); err != nil {
			return err
		}
	}
	installed := []application.Plugin{
		directory.Module(app, client, securityRuntime, cfg.Grid.PageSize),
		projects.Module(app, client, securityRuntime, cfg.Grid.PageSize),
	}
	var apps *application.Registry
	catalog.Source = func() (locale.State, error) { return locales.WithPlugins(apps.ImportLocales) }
	if hasAdministration(cfg) {
		plugin, err := administration.New(app, cfg, administration.Options{
			Auth: &securityRuntime.Runtime, Navigation: securityRuntime.Navigation, Translations: *catalog,
		})
		if err != nil {
			return err
		}
		installed = append(installed, plugin)
	}
	apps, err := application.New(enabledPlugins(cfg), installed...)
	if err != nil {
		return err
	}
	app.SetApplications(apps)
	if err := security.RegisterRoutes(app.Router(), &security.AuthController{Security: securityRuntime, Applications: apps, PublicDirectory: cfg.HTTP.SPA.Directory, LiveCatalogDirectory: catalog.Directory}); err != nil {
		return err
	}
	if err := demo.RegisterLocalLogins(app.Router(), cfg); err != nil {
		return err
	}
	return apps.MountWithRouter(app.Router())
}
