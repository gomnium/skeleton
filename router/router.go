package router

import (
	"errors"

	authorization "github.com/gomnium/gomnium/auth/middleware/rbac"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/router"
	appcontroller "github.com/gomnium/skeleton/controller"
)

type Dependencies struct {
	Authorization *authorization.Adapter
	Bindings      *controller.Bindings
	Employees     *appcontroller.EmployeeController
	Departments   *appcontroller.DepartmentController
	Projects      *appcontroller.ProjectController
}

// Actions retains actual native bindings for Grid construction after Finalize.
type Actions struct {
	EmployeeDetails, DepartmentDetails, ProjectDetails *controller.BoundAction
	DepartmentOptions, ProjectOptions                  *controller.BoundAction
	EmployeeCreate, EmployeeEdit, EmployeeDelete       *controller.BoundAction
}

// Register explicitly installs all application routes. Server has already
// installed static/SPA/health hosting. Directory routes always require Auth/RBAC.
func Register(r *router.Router, d Dependencies) (Actions, error) {
	var out Actions
	if r == nil || d.Bindings == nil || d.Employees == nil || d.Departments == nil || d.Projects == nil || d.Authorization == nil {
		return out, errors.New("routes require router, bindings and controllers")
	}

	api, err := r.Group("/api", router.GroupOptions{Access: router.Secure})
	if err != nil {
		return out, err
	}
	if err = RegisterDirectory(api, d, &out); err != nil {
		return out, err
	}
	err = RegisterProjects(api, d, &out)
	return out, err
}

func RegisterDirectory(api *router.Group, d Dependencies, out *Actions) error {
	if err := employees(api, d, out); err != nil {
		return err
	}
	return departments(api, d, out)
}
func RegisterProjects(api *router.Group, d Dependencies, out *Actions) error {
	return projects(api, d, out)
}

func bind(b *controller.Bindings, group *router.Group, owner, action, method, path string, fn controller.Func, options router.RouteOptions) (*controller.BoundAction, error) {
	bound, err := b.Bind(owner, action, fn, func(o *controller.Options) error {
		o.RejectUnknownFields = true
		o.StrictResponse = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	options.Wildcard = "/" + owner + "/grid/{grid...}"
	options.Operation = action
	switch action {
	case "details", "edit", "delete":
		options.Operation = "record"
	}
	options.Grid = owner
	options.Name = owner + "." + action
	if err = bound.Handle(group, method, path, options); err != nil {
		return nil, err
	}
	return bound, nil
}
