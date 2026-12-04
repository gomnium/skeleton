package router

import "github.com/gomnium/gomnium/router"

func departments(api *router.Group, d Dependencies, out *Actions) (err error) {
	c := d.Departments
	if _, err = bind(d.Bindings, api, "departments", "list", "GET", "/departments", c.List, d.Authorization.Protect(router.RouteOptions{}, "departments:read")); err != nil {
		return err
	}
	if out.DepartmentDetails, err = bind(d.Bindings, api, "departments", "details", "GET", "/departments/{id}", c.Details, d.Authorization.Protect(router.RouteOptions{}, "departments:read", "departments.data:read", "employees:read", "employees.data:read")); err != nil {
		return err
	}
	if _, err = bind(d.Bindings, api, "departments", "schema", "GET", "/grids/departments/schema", c.Schema, d.Authorization.Protect(router.RouteOptions{}, "departments:read")); err != nil {
		return err
	}
	_, err = bind(d.Bindings, api, "departments", "query", "POST", "/grids/departments/query", c.Query, d.Authorization.Protect(router.RouteOptions{}, "departments:read"))
	return err
}
