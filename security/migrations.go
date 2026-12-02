package security

import (
	"context"
	"database/sql"

	policy "github.com/gomnium/gomnium/auth/rbac/store/orm"
	sessions "github.com/gomnium/gomnium/auth/session/postgres"
	accounts "github.com/gomnium/gomnium/auth/store/orm"
	"github.com/gomnium/gomnium/database/migrate"
)

func Migrations(db *sql.DB) ([]*migrate.Runner, error) {
	out := []*migrate.Runner{}
	for _, newRunner := range []func(*sql.DB) (*migrate.Runner, error){accounts.Migrations, sessions.Migrations, policy.Migrations} {
		r, e := newRunner(db)
		if e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, nil
}
func CheckReady(ctx context.Context, db *sql.DB) error {
	runners, err := Migrations(db)
	if err != nil {
		return err
	}
	for _, r := range runners {
		if err = r.CheckReady(ctx); err != nil {
			return err
		}
	}
	return nil
}
