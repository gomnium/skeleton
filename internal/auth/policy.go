// Package auth composes framework Auth/RBAC. It contains application grants,
// never an authentication, session, permission evaluator or persistence engine.
package auth

import (
	"github.com/gomnium/gomnium/auth/admin"
	"github.com/gomnium/gomnium/auth/apikey"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/grid"
	administration "github.com/gomnium/plugin-administration/backend"
)

const Monitoring = administration.ReadPermission

const Management = "policy:manage"

var employeeFields = []string{"id", "first_name", "last_name", "email", "birth_date", "status", "skills", "created_at", "updated_at", "department_id", "department", "projects"}

// Policy maps a fixed inventory to exact resource/operation grants. New fields deny.
func Policy(a *rbac.Authorizer, resource string) (*grid.RBACPolicy, error) {
	fields := map[string]map[grid.Operation]string{}
	ordinary := resource + ".data:read"
	names := employeeFields
	switch resource {
	case "employees":
	case "departments":
		ordinary = resource + ":read"
		names = []string{"id", "name", "description", "active", "employees"}
	case "projects":
		names = []string{"id", "name", "description", "status", "start_date", "budget", "created_at", "employees"}
	default:
		return nil, grid.ErrConfiguration
	}
	for _, f := range names {
		fields[f] = map[grid.Operation]string{}
		for _, op := range []grid.Operation{grid.Read, grid.FilterPermission, grid.SortPermission, grid.OptionsPermission, grid.IdentityPermission} {
			fields[f][op] = ordinary
		}
		if resource == "employees" {
			fields[f][grid.CreatePermission] = resource + ".data:create"
			fields[f][grid.UpdatePermission] = resource + ".data:update"
		}
	}
	if resource == "employees" {
		fields["salary"] = map[grid.Operation]string{}
		for _, op := range []grid.Operation{grid.CreatePermission, grid.UpdatePermission} {
			fields["projects"][op] = "employees.projects:" + string(op)
		}
		for _, op := range []grid.Operation{grid.Read, grid.CreatePermission, grid.UpdatePermission, grid.FilterPermission, grid.SortPermission} {
			fields["salary"][op] = "employees.salary:" + string(op)
		}
	}
	return grid.NewRBACPolicy(a, resource+":read", fields, map[string]string{"details": resource + ":read", "create": resource + ":create", "edit": resource + ":update", "delete": resource + ":delete"})
}

// Grants are direct grants; Manager inherits Employee, Administrator inherits Manager.
func Grants(role string) []string {
	switch role {
	case "employee":
		return []string{"employees:read", "employees.data:read", "departments:read", "projects:read", "projects.data:read"}
	case "manager":
		return []string{"employees.salary:read"}
	case "administrator":
		return []string{Management, administration.NavigationPointsPermission, administration.NavigationDrawersPermission, Monitoring, apikey.ReadPermission, apikey.ManagePermission, admin.ReadPermission, admin.CreatePermission, admin.StatusPermission, admin.RevokePermission, admin.ProfilePermission, admin.PasswordPermission, admin.InactivityPermission, "employees:create", "employees:update", "employees:delete", "employees.data:create", "employees.data:update", "employees.projects:create", "employees.projects:update", "employees.salary:create", "employees.salary:update", "employees.salary:filter", "employees.salary:sort"}
	}
	return nil
}

func PermissionKeys() []string {
	out := []string{}
	for _, role := range []string{"employee", "manager", "administrator"} {
		out = append(out, Grants(role)...)
	}
	return out
}
