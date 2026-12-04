package security

import (
	"database/sql"
	nav "github.com/gomnium/gomnium/application/navigation/postgres"
	profiles "github.com/gomnium/gomnium/application/profile/postgres"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	locdb "github.com/gomnium/gomnium/locale/store/orm"

	"github.com/alexedwards/scs/v2"
	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/admin"
	admindb "github.com/gomnium/gomnium/auth/admin/postgres"
	keys "github.com/gomnium/gomnium/auth/apikey/postgres"
	"github.com/gomnium/gomnium/auth/local"
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	authorization "github.com/gomnium/gomnium/auth/middleware/rbac"
	"github.com/gomnium/gomnium/auth/rbac"
	policy "github.com/gomnium/gomnium/auth/rbac/store/orm"
	"github.com/gomnium/gomnium/auth/session"
	sessions "github.com/gomnium/gomnium/auth/session/postgres"
	accounts "github.com/gomnium/gomnium/auth/store/orm"
)

type Runtime struct {
	LocaleStore      *locdb.Store
	Navigation       nav.Store
	APIKeys          *keys.Store
	Preferences      *profiles.Store
	development      bool
	Accounts         *accounts.Store
	AccountAdmin     *admin.Service
	AccountDirectory *admindb.Directory
	PolicyStore      *policy.Store
	Service          *auth.Service
	Local            *local.Provider
	Browser          *session.Manager
	Authentication   *authentication.Adapter
	Authorization    *authorization.Adapter
	Authorizer       *rbac.Authorizer
}

func New(db *sql.DB, origin string, development bool) (*Runtime, error) {
	return NewWithInactivityDefault(db, origin, development, 0)
}
func NewWithInactivityDefault(db *sql.DB, origin string, development bool, days int) (*Runtime, error) {
	r := &Runtime{development: development, Navigation: nav.Store{DB: db}}
	var err error
	if r.LocaleStore, err = locdb.New(locdb.Options{DB: db, Dialect: "postgres"}); err != nil {
		return nil, err
	}
	if r.Preferences, err = profiles.New(db); err != nil {
		return nil, err
	}
	if r.Accounts, err = accounts.New(accounts.Options{DB: db, Dialect: "postgres"}); err != nil {
		return nil, err
	}
	if r.PolicyStore, err = policy.New(policy.Options{DB: db, Dialect: "postgres", ManagementPermission: Management}); err != nil {
		return nil, err
	}
	if r.Local, err = local.New(local.Options{Store: r.Accounts}); err != nil {
		return nil, err
	}
	if r.Service, err = auth.NewService(auth.Options{Store: r.Accounts}); err != nil {
		return nil, err
	}
	if r.Authorizer, err = rbac.New(r.PolicyStore); err != nil {
		return nil, err
	}
	if r.APIKeys, err = keys.New(db, r.PolicyStore, r.Authorizer, Management); err != nil {
		return nil, err
	}
	if r.Authorization, err = authorization.New(r.Authorizer); err != nil {
		return nil, err
	}
	directory, err := admindb.NewWithInactivityDefault(db, days)
	if err != nil {
		return nil, err
	}
	r.AccountDirectory = directory
	r.AccountAdmin, err = admin.New(directory, r.Accounts, r.Authorizer, r.Local, nil)
	if err != nil {
		return nil, err
	}
	raw := scs.New()
	persistent, err := sessions.New(sessions.Options{DB: db, ActivityCodec: raw.Codec})
	if err != nil {
		return nil, err
	}
	raw.Store = persistent
	if r.Browser, err = session.New(session.Options{Manager: raw, Origin: origin, AllowLocalhost: development}); err != nil {
		return nil, err
	}
	if r.Authentication, err = authentication.New(r.Service, r.Browser); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Runtime) AccountGrid(size int, detail, edit, create *controller.BoundAction) (*grid.Grid, error) {
	return r.AccountDirectory.Grid(r.Authorizer, size, detail, edit, create)
}
