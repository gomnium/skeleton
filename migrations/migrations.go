// Package migrations owns only the Skeleton Atlas history. It never runs at import.
package migrations

import (
	"context"
	"database/sql"
	"embed"

	"github.com/gomnium/gomnium/database/migrate"
)

//go:embed *.sql atlas.sum
var files embed.FS

const HistoryTable = "gomnium_skeleton_atlas_revisions"

func New(db *sql.DB) (*migrate.Runner, error) {
	return migrate.New(db, files, HistoryTable, "departments", "employees", "projects", "employee_projects")
}

// CheckApplied checks the application's complete required migration history without
// creating a ledger or modifying schema. Full drift validation is a deploy gate.
func CheckApplied(ctx context.Context, db *sql.DB) error {
	runner, err := New(db)
	if err != nil {
		return err
	}
	return runner.CheckReady(ctx)
}
