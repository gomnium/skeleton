package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/google/uuid"
)

// SeedDevelopment is additive and runs only in an explicitly development Runtime.
// It never removes old grants, definitions, assignments, or users. Declared parent
// links are reapplied. Policy reductions require explicit operator revocation or
// a fresh disposable development database; see README.md.
// All passwords must be supplied; existing credentials are verified and never
// overwritten.
// Each framework operation is atomic; reruns resume a partial initialization.
func (r *Runtime) SeedDevelopment(ctx context.Context) error {
	if r == nil || !r.development {
		return errors.New("seed requires development environment")
	}
	roles := []string{"administrator", "employee", "manager"}
	users := map[string]auth.User{}
	passwords := map[string]string{}
	logins := map[string]string{}
	seen := map[string]bool{}
	for _, role := range roles {
		password := os.Getenv("GOMNIUM_DEMO_" + strings.ToUpper(role) + "_PASSWORD")
		if len(password) < 15 || len(password) > 1024 {
			return fmt.Errorf("supply a 15..1024 byte development password for %s", role)
		}
		passwords[role] = password
		login := os.Getenv("GOMNIUM_DEMO_" + strings.ToUpper(role) + "_LOGIN")
		if login == "" {
			login = role
		}
		if strings.TrimSpace(login) != login || len(login) > 512 || strings.ContainsAny(login, "\x00\r\n") || seen[login] {
			return errors.New("development identifiers must be valid and distinct")
		}
		logins[role] = login
		seen[login] = true
	}
	for _, role := range roles {
		login := logins[role]
		user, err := r.EnsureLocalAccount(ctx, auth.Credentials{Identifier: login, Password: passwords[role]})
		if err != nil {
			return err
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
	// Catalog validates the actor's current management authority.
	inventory, err := r.PolicyStore.Catalog(ctx, actor)
	if err != nil {
		return err
	}
	roleIDs := map[string]uuid.UUID{}
	for _, role := range inventory.Roles {
		roleIDs[role.Key] = role.ID
	}
	for _, key := range roles {
		if _, exists := roleIDs[key]; !exists {
			role, e := r.PolicyStore.CreateRole(ctx, actor, rbac.RoleInput{Key: key, Name: key})
			if e != nil {
				return e
			}
			roleIDs[key] = role.ID
		}
	}
	if err = r.PolicyStore.SetParent(ctx, actor, roleIDs["manager"], roleIDs["employee"]); err != nil {
		return err
	}
	if err = r.PolicyStore.SetParent(ctx, actor, roleIDs["administrator"], roleIDs["manager"]); err != nil {
		return err
	}
	permissionIDs := map[string]uuid.UUID{}
	for _, permission := range inventory.Permissions {
		permissionIDs[permission.Key] = permission.ID
	}
	for _, role := range roles {
		for _, key := range Grants(role) {
			if _, exists := permissionIDs[key]; !exists {
				permission, e := r.PolicyStore.CreatePermission(ctx, actor, key, "Skeleton demonstration permission")
				if e != nil {
					return e
				}
				permissionIDs[key] = permission.ID
			}
			if err = r.PolicyStore.GrantPermission(ctx, actor, roleIDs[role], permissionIDs[key]); err != nil && !errors.Is(err, rbac.ErrConflict) {
				return err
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
