package directory

import (
	authorization "github.com/gomnium/gomnium/auth/middleware/rbac"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/router"
)

// Routes declares only the domain actions and their access rules. Grid derives
// standard read bindings, controller descriptors and client operations.
func Routes(a *authorization.Adapter, e *EmployeeController, d *DepartmentController) controller.Manifest {
	employee := func(op string) router.RouteOptions { return a.Protect(router.RouteOptions{}, "employees:"+op) }
	read := employee("read")
	actions := append(grid.ReadEndpoints("employees", e, read, read),
		grid.Endpoint("employees", "create", "Create", "POST", "/employees", e.Create, employee("create")),
		grid.Endpoint("employees", "edit", "Edit", "PATCH", "/employees/{id}", e.Update, employee("update")),
		grid.Endpoint("employees", "delete", "Delete", "DELETE", "/employees/{id}", e.Delete, employee("delete")),
		grid.Endpoint("employees", "department_options", "Department options", "POST", "/grids/employees/options/department", e.DepartmentOptions, read),
		grid.Endpoint("employees", "project_options", "Project options", "POST", "/grids/employees/options/projects", e.ProjectOptions, read))
	dept := a.Protect(router.RouteOptions{}, "departments:read")
	details := a.Protect(router.RouteOptions{}, "departments:read", "employees:read", "employees.data:read")
	return controller.Manifest{
		{Metadata: controller.Metadata{ID: "employees", Title: "Employees", Subtitle: "Authenticated directory", SourceLanguage: "en"}, Endpoints: actions},
		{Metadata: controller.Metadata{ID: "departments", Title: "Departments", Subtitle: "Authenticated directory", SourceLanguage: "en"}, Endpoints: grid.ReadEndpoints("departments", d, dept, details)},
	}
}
