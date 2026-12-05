package projects

import (
	authorization "github.com/gomnium/gomnium/auth/middleware/rbac"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/router"
)

func Routes(a *authorization.Adapter, c *ProjectController) controller.Manifest {
	read := a.Protect(router.RouteOptions{}, "projects:read")
	details := a.Protect(router.RouteOptions{}, "projects:read", "projects.data:read", "employees:read", "employees.data:read")
	return controller.Manifest{{
		Metadata:  controller.Metadata{ID: "projects", Title: "Projects", Subtitle: "Authenticated directory", SourceLanguage: "en"},
		Endpoints: grid.ReadEndpoints("projects", c, read, details),
	}}
}
