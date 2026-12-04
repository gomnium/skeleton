package router

import "github.com/gomnium/gomnium/router"

func projects(api *router.Group, d Dependencies, out *Actions) (err error) {
	c := d.Projects
	if _, err = bind(d.Bindings, api, "projects", "list", "GET", "/projects", c.List, d.Authorization.Protect(router.RouteOptions{}, "projects:read")); err != nil {
		return err
	}
	if out.ProjectDetails, err = bind(d.Bindings, api, "projects", "details", "GET", "/projects/{id}", c.Details, d.Authorization.Protect(router.RouteOptions{}, "projects:read", "projects.data:read", "employees:read", "employees.data:read")); err != nil {
		return err
	}
	if _, err = bind(d.Bindings, api, "projects", "schema", "GET", "/grids/projects/schema", c.Schema, d.Authorization.Protect(router.RouteOptions{}, "projects:read")); err != nil {
		return err
	}
	_, err = bind(d.Bindings, api, "projects", "query", "POST", "/grids/projects/query", c.Query, d.Authorization.Protect(router.RouteOptions{}, "projects:read"))
	return err
}
