package tests

import (
	"net/http"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	authorization "github.com/gomnium/gomnium/auth/middleware/rbac"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/config/koanf"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/router/stdlib"
	"github.com/gomnium/gomnium/server"
	appcontroller "github.com/gomnium/skeleton/controller"
	appgrid "github.com/gomnium/skeleton/grid"
	"github.com/gomnium/skeleton/models"
	approuter "github.com/gomnium/skeleton/router"
	"github.com/gomnium/skeleton/security"
	"github.com/gomnium/skeleton/services"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type backend struct {
	Handler                          http.Handler
	Client                           *models.Client
	Employees, Departments, Projects *grid.Grid
	Routes                           approuter.Actions
}

func newBackend(t *testing.T, client *models.Client) backend {
	t.Helper()
	r, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	return backendOnRouter(t, client, r)
}

func backendOnRouter(t *testing.T, client *models.Client, r *router.Router, persistent ...*security.Runtime) backend {
	t.Helper()
	var a *rbac.Authorizer
	var az *authorization.Adapter
	if len(persistent) > 0 {
		sec := persistent[0]
		a = sec.Authorizer
		az = sec.Authorization
		check(t, r.Use(sec.Authentication.Middleware))
		check(t, r.SetGuard(sec.Authentication))
		check(t, approuter.Auth(r, &appcontroller.AuthController{Security: sec}))
	} else {
		a, az = testSecurity(t, r)
	}
	ep, err := security.Policy(a, "employees")
	check(t, err)
	dp, err := security.Policy(a, "departments")
	check(t, err)
	pp, err := security.Policy(a, "projects")
	check(t, err)
	es, err := services.NewEmployeeService(client)
	check(t, err)
	ds, err := services.NewDepartmentService(client)
	check(t, err)
	ps, err := services.NewProjectService(client)
	check(t, err)
	ec, err := appcontroller.NewEmployeeController(es)
	check(t, err)
	dc, err := appcontroller.NewDepartmentController(ds)
	check(t, err)
	pc, err := appcontroller.NewProjectController(ps)
	check(t, err)
	descriptors, err := appcontroller.Descriptors()
	check(t, err)
	bindings, err := controller.NewBindings(r, descriptors...)
	check(t, err)
	actions, err := approuter.Register(r, approuter.Dependencies{Authorization: az, Bindings: bindings, Employees: ec, Departments: dc, Projects: pc})
	check(t, err)
	h, err := bindings.Finalize()
	check(t, err)
	cfg, err := server.Load(koanf.Options{Files: []koanf.File{{Path: "../config.json"}}, Env: map[string]string{"GOMNIUM_GRID__PAGE_SIZE": "grid.page_size"}})
	check(t, err)
	dc.Grid, err = appgrid.Departments(cfg.Grid.PageSize, client, actions.DepartmentDetails, dp)
	check(t, err)
	pc.Grid, err = appgrid.Projects(cfg.Grid.PageSize, client, actions.ProjectDetails, pp)
	check(t, err)
	ec.Grid, err = appgrid.Employees(cfg.Grid.PageSize, client, actions.EmployeeDetails, actions.DepartmentOptions, actions.ProjectOptions, dc.Grid, pc.Grid, ep, actions.EmployeeCreate, actions.EmployeeEdit, actions.EmployeeDelete)
	check(t, err)
	if len(persistent) > 0 {
		h = persistent[0].Browser.Middleware(h)
	}
	es.Authorizer = a
	es.Grid = ec.Grid
	return backend{Handler: h, Client: client, Employees: ec.Grid, Departments: dc.Grid, Projects: pc.Grid, Routes: actions}
}

func mockBackend(t *testing.T) (backend, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	check(t, err)
	t.Cleanup(func() { check(t, mock.ExpectationsWereMet()); _ = db.Close() })
	client, err := models.NewClient(db, "postgres")
	check(t, err)
	return newBackend(t, client), mock
}
