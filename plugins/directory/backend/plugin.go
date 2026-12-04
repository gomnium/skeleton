package directory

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
	return application.Plugin{ApplicationOwned: true, Entry: application.Entry{ID: "directory", API: 1}, Pages: []application.Page{{MenuPosition: 10, MenuTitleKey: "grids.employees.title", MenuIcon: "people", MenuSection: "People", MenuSectionKey: "directory.people", ID: "employees", Title: "Employees", Permission: "employees:read", Grid: "employees"}, {MenuPosition: 20, MenuTitleKey: "grids.departments.title", MenuIcon: "building", MenuSection: "Organization", MenuSectionKey: "directory.organization", ID: "departments", Title: "Departments", Permission: "departments:read", Grid: "departments"}}, AnyPermission: []string{"employees:read", "departments:read"}, Mount: func() (func() error, error) {
		es, err := services.NewEmployeeService(client)
		if err != nil {
			return nil, err
		}
		ds, err := services.NewDepartmentService(client)
		if err != nil {
			return nil, err
		}
		ec, err := appcontroller.NewEmployeeController(es)
		if err != nil {
			return nil, err
		}
		dc, err := appcontroller.NewDepartmentController(ds)
		if err != nil {
			return nil, err
		}
		var actions approuter.Actions
		return plugins.BindGrids(s, []string{"employees", "departments"}, func(g *router.Group, b *controller.Bindings) error {
			return approuter.RegisterDirectory(g, approuter.Dependencies{Bindings: b, Authorization: sec.Authorization, Employees: ec, Departments: dc}, &actions)
		}, func() ([]*grid.Grid, error) {
			dp, err := security.Policy(sec.Authorizer, "departments")
			if err != nil {
				return nil, err
			}
			dc.Grid, err = appgrid.Departments(size, client, actions.DepartmentDetails, dp)
			if err != nil {
				return nil, err
			}
			pp, err := security.Policy(sec.Authorizer, "projects")
			if err != nil {
				return nil, err
			}
			// The employee form owns this authorized lookup, even in a Directory-only install.
			lookup, err := appgrid.Projects(size, client, nil, pp)
			if err != nil {
				return nil, err
			}
			ep, err := security.Policy(sec.Authorizer, "employees")
			if err != nil {
				return nil, err
			}
			ec.Grid, err = appgrid.Employees(size, client, actions.EmployeeDetails, actions.DepartmentOptions, actions.ProjectOptions, dc.Grid, lookup, ep, actions.EmployeeCreate, actions.EmployeeEdit, actions.EmployeeDelete)
			if err != nil {
				return nil, err
			}
			es.Authorizer = sec.Authorizer
			es.Grid = ec.Grid
			return []*grid.Grid{dc.Grid, ec.Grid}, nil
		})
	}}
}
