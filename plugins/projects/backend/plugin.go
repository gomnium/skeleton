package projects

import (
	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/server"
	appcontroller "github.com/gomnium/skeleton/controller"
	appgrid "github.com/gomnium/skeleton/grid"
	"github.com/gomnium/skeleton/models"
	"github.com/gomnium/skeleton/plugins"
	approuter "github.com/gomnium/skeleton/router"
	"github.com/gomnium/skeleton/security"
	"github.com/gomnium/skeleton/services"
)

func Plugin(s *server.Server, client *models.Client, sec *security.Runtime, size int) application.Plugin {
	return application.Plugin{ApplicationOwned: true, Entry: application.Entry{ID: "projects", API: 1}, Pages: []application.Page{{MenuPosition: 10, MenuTitleKey: "grids.projects.title", MenuIcon: "briefcase", MenuSection: "Work", MenuSectionKey: "directory.work", ID: "projects", Title: "Projects", Permission: "projects:read", Grid: "projects"}}, AnyPermission: []string{"projects:read"}, Mount: func() (func() error, error) {
		ps, err := services.NewProjectService(client)
		if err != nil {
			return nil, err
		}
		pc, err := appcontroller.NewProjectController(ps)
		if err != nil {
			return nil, err
		}
		var actions approuter.Actions
		return plugins.BindGrids(s, []string{"projects"}, func(g *router.Group, b *controller.Bindings) error {
			return approuter.RegisterProjects(g, approuter.Dependencies{Bindings: b, Authorization: sec.Authorization, Projects: pc}, &actions)
		}, func() ([]*grid.Grid, error) {
			policy, err := security.Policy(sec.Authorizer, "projects")
			if err != nil {
				return nil, err
			}
			pc.Grid, err = appgrid.Projects(size, client, actions.ProjectDetails, policy)
			return []*grid.Grid{pc.Grid}, err
		})
	}}
}
