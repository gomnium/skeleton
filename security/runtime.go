package security

import (
	"database/sql"

	"github.com/alexedwards/scs/v2"
	"github.com/gomnium/gomnium/auth"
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
	development    bool
	Accounts       *accounts.Store
	PolicyStore    *policy.Store
	Service        *auth.Service
	Local          *local.Provider
	Browser        *session.Manager
	Authentication *authentication.Adapter
	Authorization  *authorization.Adapter
	Authorizer     *rbac.Authorizer
}

func New(db *sql.DB, origin string, development bool) (*Runtime, error) {
	r := &Runtime{development: development}
	var err error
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
	if r.Authorization, err = authorization.New(r.Authorizer); err != nil {
		return nil, err
	}
	persistent, err := sessions.New(sessions.Options{DB: db})
	if err != nil {
		return nil, err
	}
	raw := scs.New()
	raw.Store = persistent
	if r.Browser, err = session.New(session.Options{Manager: raw, Origin: origin, AllowLocalhost: development}); err != nil {
		return nil, err
	}
	if r.Authentication, err = authentication.New(r.Service, r.Browser); err != nil {
		return nil, err
	}
	return r, nil
}
