package auth

import (
	"database/sql"

	nav "github.com/gomnium/gomnium/application/navigation/postgres"
	profiles "github.com/gomnium/gomnium/application/profile/postgres"
	authpg "github.com/gomnium/gomnium/auth/postgres"
	locdb "github.com/gomnium/gomnium/locale/store/orm"
)

type Runtime struct {
	authpg.Runtime
	LocaleStore *locdb.Store
	Navigation  nav.Store
	Preferences *profiles.Store
	development bool
}

func New(db *sql.DB, origin string, development bool) (*Runtime, error) {
	return NewWithInactivityDefault(db, origin, development, 0)
}

func NewWithInactivityDefault(db *sql.DB, origin string, development bool, days int) (*Runtime, error) {
	accounts, err := authpg.New(db, authpg.Options{
		Origin: origin, AllowLocalhost: development,
		ManagementPermission: Management, InactivityDays: days,
	})
	if err != nil {
		return nil, err
	}
	r := &Runtime{Runtime: *accounts, development: development, Navigation: nav.Store{DB: db}}
	if r.LocaleStore, err = locdb.New(locdb.Options{DB: db, Dialect: "postgres"}); err != nil {
		return nil, err
	}
	if r.Preferences, err = profiles.New(db); err != nil {
		return nil, err
	}
	return r, nil
}
