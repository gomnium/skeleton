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
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/models"
	"github.com/gomnium/skeleton/modules/directory"
	"github.com/gomnium/skeleton/modules/projects"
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
		check(t, security.RegisterRoutes(r, &security.AuthController{Security: sec}))
	} else {
		a, az = testSecurity(t, r)
	}
	ep, err := security.Policy(a, "employees")
	check(t, err)
	dp, err := security.Policy(a, "departments")
	check(t, err)
	pp, err := security.Policy(a, "projects")
	check(t, err)
	es, err := directory.NewEmployeeService(client)
	check(t, err)
	ds, err := directory.NewDepartmentService(client)
	check(t, err)
	ps, err := projects.NewProjectService(client)
	check(t, err)
	ec, err := directory.NewEmployeeController(es)
	check(t, err)
	dc, err := directory.NewDepartmentController(ds)
	check(t, err)
	pc, err := projects.NewProjectController(ps)
	check(t, err)
	defs := append(directory.Routes(az, ec, dc), projects.Routes(az, pc)...)
	api, err := r.Group("/api", router.GroupOptions{Access: router.Secure})
	check(t, err)
	bindings, actions, err := defs.Mount(r, api, controller.StrictJSON(0))
	check(t, err)
	h, err := bindings.Finalize()
	check(t, err)
	cfg, err := server.Load(koanf.Options{Files: []koanf.File{{Path: "../config/config.json"}}, Env: map[string]string{"GOMNIUM_GRID__PAGE_SIZE": "grid.page_size"}})
	check(t, err)
	dc.Grid, err = directory.Departments(cfg.Grid.PageSize, client, actions["departments"]["details"], dp)
	check(t, err)
	pc.Grid, err = projects.Projects(cfg.Grid.PageSize, client, actions["projects"]["details"], pp)
	check(t, err)
	ec.Grid, err = directory.Employees(cfg.Grid.PageSize, client, actions["employees"]["details"], actions["employees"]["department_options"], actions["employees"]["project_options"], dc.Grid, pc.Grid, ep, actions["employees"]["create"], actions["employees"]["edit"], actions["employees"]["delete"])
	check(t, err)
	if len(persistent) > 0 {
		h = persistent[0].Browser.Middleware(h)
	}
	es.Authorizer = a
	es.Grid = ec.Grid
	return backend{Handler: h, Client: client, Employees: ec.Grid, Departments: dc.Grid, Projects: pc.Grid}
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
