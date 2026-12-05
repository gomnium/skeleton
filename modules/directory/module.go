package directory

import (
	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"

	"github.com/gomnium/gomnium/server"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/internal/gridkit"
	"github.com/gomnium/skeleton/models"
	"github.com/gomnium/skeleton/modules/projects"
)

func Module(s *server.Server, client *models.Client, sec *security.Runtime, size int) application.Plugin {
	return application.Plugin{
		ApplicationOwned: true,
		Entry:            application.Entry{ID: "directory", API: 1},
		Pages: []application.Page{
			{MenuPosition: 10, MenuTitleKey: "grids.employees.title", MenuIcon: "people", MenuSection: "People", MenuSectionKey: "directory.people", ID: "employees", Title: "Employees", Permission: "employees:read", Grid: "employees"},
			{MenuPosition: 20, MenuTitleKey: "grids.departments.title", MenuIcon: "building", MenuSection: "Organization", MenuSectionKey: "directory.organization", ID: "departments", Title: "Departments", Permission: "departments:read", Grid: "departments"},
		},
		AnyPermission: []string{"employees:read", "departments:read"},
		Mount: func() (func() error, error) {
			es, err := NewEmployeeService(client)
			if err != nil {
				return nil, err
			}
			ds, err := NewDepartmentService(client)
			if err != nil {
				return nil, err
			}
			ec, err := NewEmployeeController(es)
			if err != nil {
				return nil, err
			}
			dc, err := NewDepartmentController(ds)
			if err != nil {
				return nil, err
			}
			return gridkit.Mount(s, Routes(sec.Authorization, ec, dc), func(actions controller.Actions) ([]*grid.Grid, error) {
				dp, err := security.Policy(sec.Authorizer, "departments")
				if err != nil {
					return nil, err
				}
				dc.Grid, err = Departments(size, client, actions["departments"]["details"], dp)
				if err != nil {
					return nil, err
				}
				pp, err := security.Policy(sec.Authorizer, "projects")
				if err != nil {
					return nil, err
				}
				// The employee form owns this authorized lookup, even in a Directory-only install.
				lookup, err := projects.Projects(size, client, nil, pp)
				if err != nil {
					return nil, err
				}
				ep, err := security.Policy(sec.Authorizer, "employees")
				if err != nil {
					return nil, err
				}
				ec.Grid, err = Employees(size, client, actions["employees"]["details"], actions["employees"]["department_options"], actions["employees"]["project_options"], dc.Grid, lookup, ep, actions["employees"]["create"], actions["employees"]["edit"], actions["employees"]["delete"])
				if err != nil {
					return nil, err
				}
				es.Authorizer = sec.Authorizer
				es.Grid = ec.Grid
				return []*grid.Grid{dc.Grid, ec.Grid}, nil
			})
		},
	}
}
