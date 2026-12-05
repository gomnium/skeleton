package projects

import (
	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"

	"github.com/gomnium/gomnium/server"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/internal/gridkit"
	"github.com/gomnium/skeleton/models"
)

func Module(s *server.Server, client *models.Client, sec *security.Runtime, size int) application.Plugin {
	return application.Plugin{
		ApplicationOwned: true,
		Entry:            application.Entry{ID: "projects", API: 1},
		Pages: []application.Page{
			{MenuPosition: 10, MenuTitleKey: "grids.projects.title", MenuIcon: "briefcase", MenuSection: "Work", MenuSectionKey: "directory.work", ID: "projects", Title: "Projects", Permission: "projects:read", Grid: "projects"},
		},
		AnyPermission: []string{"projects:read"},
		Mount: func() (func() error, error) {
			ps, err := NewProjectService(client)
			if err != nil {
				return nil, err
			}
			pc, err := NewProjectController(ps)
			if err != nil {
				return nil, err
			}
			return gridkit.Mount(s, Routes(sec.Authorization, pc), func(actions controller.Actions) ([]*grid.Grid, error) {
				policy, err := security.Policy(sec.Authorizer, "projects")
				if err != nil {
					return nil, err
				}
				pc.Grid, err = Projects(size, client, actions["projects"]["details"], policy)
				return []*grid.Grid{pc.Grid}, err
			})
		},
	}
}
