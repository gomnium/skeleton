package router

import "github.com/gomnium/gomnium/router"

func employees(api *router.Group, d Dependencies, out *Actions) (err error) {
	c := d.Employees
	if _, err = bind(d.Bindings, api, "employees", "list", "GET", "/employees", c.List, d.Authorization.Protect(router.RouteOptions{}, "employees:read")); err != nil {
		return err
	}
	if out.EmployeeDetails, err = bind(d.Bindings, api, "employees", "details", "GET", "/employees/{id}", c.Details, d.Authorization.Protect(router.RouteOptions{}, "employees:read")); err != nil {
		return err
	}
	if _, err = bind(d.Bindings, api, "employees", "schema", "GET", "/grids/employees/schema", c.Schema, d.Authorization.Protect(router.RouteOptions{}, "employees:read")); err != nil {
		return err
	}
	if _, err = bind(d.Bindings, api, "employees", "query", "POST", "/grids/employees/query", c.Query, d.Authorization.Protect(router.RouteOptions{}, "employees:read")); err != nil {
		return err
	}
	if out.DepartmentOptions, err = bind(d.Bindings, api, "employees", "department_options", "POST", "/grids/employees/options/department", c.DepartmentOptions, d.Authorization.Protect(router.RouteOptions{}, "employees:read")); err != nil {
		return err
	}
	if out.EmployeeCreate, err = bind(d.Bindings, api, "employees", "create", "POST", "/employees", c.Create, d.Authorization.Protect(router.RouteOptions{}, "employees:create")); err != nil {
		return err
	}
	if out.EmployeeEdit, err = bind(d.Bindings, api, "employees", "edit", "PATCH", "/employees/{id}", c.Update, d.Authorization.Protect(router.RouteOptions{}, "employees:update")); err != nil {
		return err
	}
	if out.EmployeeDelete, err = bind(d.Bindings, api, "employees", "delete", "DELETE", "/employees/{id}", c.Delete, d.Authorization.Protect(router.RouteOptions{}, "employees:delete")); err != nil {
		return err
	}
	out.ProjectOptions, err = bind(d.Bindings, api, "employees", "project_options", "POST", "/grids/employees/options/projects", c.ProjectOptions, d.Authorization.Protect(router.RouteOptions{}, "employees:read"))
	return err
}
