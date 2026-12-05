package auth

import (
	"database/sql"

	nav "github.com/gomnium/gomnium/application/navigation/postgres"
	profiles "github.com/gomnium/gomnium/application/profile/postgres"
	authpg "github.com/gomnium/gomnium/auth/postgres"
	"github.com/gomnium/gomnium/database/migrate"
	fieldrules "github.com/gomnium/gomnium/grid/fieldreview/postgres"
	localeMigration "github.com/gomnium/gomnium/locale/store/orm/migrate"
)

// Histories lists the services used regardless of which UI modules are enabled.
func Histories() []migrate.Factory {
	return append(authpg.Histories(), profiles.Migrations, localeMigration.New, nav.Migrations, fieldrules.Migrations)
}

func Migrations(db *sql.DB) (migrate.Plan, error) {
	return migrate.NewPlan(db, Histories()...)
}
