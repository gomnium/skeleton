package security

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/rbac"
	rbmodels "github.com/gomnium/gomnium/auth/rbac/store/orm/models"
	"github.com/gomnium/gomnium/orm"
	"github.com/google/uuid"
)

// SeedDevelopment is additive and runs only in an explicitly development Runtime.
// It never removes old grants, definitions, assignments, or users. Declared parent
// links are reapplied. Policy reductions require explicit operator revocation or
// a fresh disposable development database; see README.md.
// All passwords must be supplied; existing credentials are verified and never
// overwritten.
// Each framework operation is atomic; reruns resume a partial initialization.
func (r *Runtime) SeedDevelopment(ctx context.Context, db *sql.DB) error {
	if r == nil || !r.development {
		return errors.New("seed requires development environment")
	}
	roles := []string{"administrator", "employee", "manager"}
	users := map[string]auth.User{}
	passwords := map[string]string{}
	logins := map[string]string{}
	seen := map[string]bool{}
	for _, role := range roles {
		password := os.Getenv("GOMNIUM_DEMO_" + upper(role) + "_PASSWORD")
		if len(password) < 15 || len(password) > 1024 {
			return fmt.Errorf("supply a 15..1024 byte development password for %s", role)
		}
		passwords[role] = password
		login := os.Getenv("GOMNIUM_DEMO_" + upper(role) + "_LOGIN")
		if login == "" {
			login = role
		}
		if len(login) > 512 || strings.ContainsAny(login, "\x00\r\n") || seen[login] {
			return errors.New("development identifiers must be valid and distinct")
		}
		logins[role] = login
		seen[login] = true
	}
	for _, role := range roles {
		login := logins[role]
		user, _, err := r.Accounts.Credential(ctx, login)
		if errors.Is(err, auth.ErrUnknownIdentity) {
			hash, e := r.Local.Hash(ctx, passwords[role])
			if e != nil {
				return e
			}
			user, err = r.Accounts.CreateLocal(ctx, login, hash)
		}
		if err != nil {
			return err
		}
		verified, e := r.Local.Verify(ctx, auth.Credentials{Identifier: login, Password: passwords[role]})
		if e != nil {
			return errors.New("development credentials do not match existing account")
		}
		if verified.Key != (auth.Key{Provider: "local", Issuer: "local", Subject: user.ID}) {
			return auth.ErrCredentials
		}
		users[role] = user
	}
	_, err := r.PolicyStore.Bootstrap(ctx, uuid.MustParse(users["administrator"].ID), rbac.RoleInput{Key: "administrator", Name: "Administrator"})
	if err != nil && !errors.Is(err, rbac.ErrInitialized) {
		return err
	}
	login := logins["administrator"]
	actor, err := r.Service.Authenticate(ctx, r.Local, auth.Credentials{Identifier: login, Password: passwords["administrator"]})
	if err != nil {
		return err
	}
	allowed, err := r.Authorizer.Check(ctx, actor, Management)
	if err != nil {
		return err
	}
	if !allowed {
		return rbac.ErrDenied
	}
	// RBAC's public generated graph supplies CLI inventory lookup; all mutations
	// and grants go through the guarded RBAC storage APIs.
	inventory, err := rbmodels.NewClient(db, "postgres")
	if err != nil {
		return err
	}
	defer inventory.Close()
	roleIDs := map[string]uuid.UUID{}
	for _, key := range roles {
		v, e := inventory.QueryRole().Where(orm.Eq("Key", key)).First(ctx)
		if errors.Is(e, orm.ErrNotFound) {
			created, x := r.PolicyStore.CreateRole(ctx, actor, rbac.RoleInput{Key: key, Name: key})
			if x != nil {
				return x
			}
			v.ID = created.ID
			e = nil
		}
		if e != nil {
			return e
		}
		roleIDs[key] = v.ID
	}
	if err = r.PolicyStore.SetParent(ctx, actor, roleIDs["manager"], roleIDs["employee"]); err != nil {
		return err
	}
	if err = r.PolicyStore.SetParent(ctx, actor, roleIDs["administrator"], roleIDs["manager"]); err != nil {
		return err
	}
	for _, key := range PermissionKeys() {
		v, e := inventory.QueryPermission().Where(orm.Eq("Key", key)).First(ctx)
		if errors.Is(e, orm.ErrNotFound) {
			created, x := r.PolicyStore.CreatePermission(ctx, actor, key, "Skeleton demonstration permission")
			if x != nil {
				return x
			}
			v.ID = created.ID
			e = nil
		}
		if e != nil {
			return e
		}
		for _, role := range roles {
			for _, grant := range Grants(role) {
				if grant == key {
					e = r.PolicyStore.GrantPermission(ctx, actor, roleIDs[role], v.ID)
					if e != nil && !errors.Is(e, rbac.ErrConflict) {
						return e
					}
				}
			}
		}
	}
	for _, role := range roles {
		err = r.PolicyStore.AssignRole(ctx, actor, uuid.MustParse(users[role].ID), roleIDs[role])
		if err != nil && !errors.Is(err, rbac.ErrConflict) {
			return err
		}
	}
	return nil
}
func upper(role string) string {
	switch role {
	case "administrator":
		return "ADMINISTRATOR"
	case "manager":
		return "MANAGER"
	default:
		return "EMPLOYEE"
	}
}
