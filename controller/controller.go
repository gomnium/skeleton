package controller

import (
	"errors"
	"slices"
	"strconv"

	"github.com/gomnium/gomnium/auth/rbac"
	gc "github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/models/ent"
	"github.com/gomnium/skeleton/services"
)

func recordID(c *gc.Context) (int, error) {
	value := c.Request.PathValue("id")
	id, err := strconv.Atoi(value)
	if err != nil || id < 1 {
		return 0, &gc.HTTPError{Status: 400, Code: "invalid_id"}
	}
	return id, nil
}

func detailError(err error) error {
	if errors.Is(err, rbac.ErrUnauthenticated) {
		return &gc.HTTPError{Status: 401, Code: "unauthenticated"}
	}
	if errors.Is(err, rbac.ErrDenied) || errors.Is(err, grid.ErrDenied) {
		return &gc.HTTPError{Status: 403, Code: "forbidden"}
	}
	var required *grid.RequiredFieldError
	if errors.As(err, &required) {
		return &gc.HTTPError{Status: 422, Code: "required_field", Message: required.Error()}
	}
	if errors.Is(err, services.ErrValidation) || ent.IsValidationError(err) {
		return &gc.HTTPError{Status: 422, Code: "invalid_fields"}
	}
	if errors.Is(err, services.ErrRelation) {
		return &gc.HTTPError{Status: 422, Code: "invalid_relation"}
	}
	// Ent constraint errors unwrap their driver error. Inspect SQLSTATE before
	// the generic constraint category; never parse or return database messages.
	var state interface{ SQLState() string }
	if errors.As(err, &state) {
		switch state.SQLState() {
		case "40001":
			return &gc.HTTPError{Status: 409, Code: "serialization_conflict"}
		case "40P01":
			return &gc.HTTPError{Status: 409, Code: "deadlock_conflict"}
		case "23505":
			return &gc.HTTPError{Status: 409, Code: "unique_conflict"}
		case "23503":
			return &gc.HTTPError{Status: 422, Code: "invalid_relation"}
		}
	}
	if ent.IsConstraintError(err) {
		return &gc.HTTPError{Status: 409, Code: "conflict"}
	}
	if errors.Is(err, orm.ErrNotFound) {
		return &gc.HTTPError{Status: 404, Code: "not_found"}
	}
	return err // Controller renders a generic 500; private SQL errors stay private.
}

// Descriptors supplies one explicit Locale/Controller manifest. No database is
// required to register source labels or to run without translated catalogs.
func Descriptors(resources ...string) ([]*gc.Descriptor, error) {
	out := make([]*gc.Descriptor, 0, 3)
	for _, item := range []struct{ id, title string }{{"employees", "Employees"}, {"departments", "Departments"}, {"projects", "Projects"}} {
		if len(resources) > 0 && !slices.Contains(resources, item.id) {
			continue
		}
		actions := []gc.ActionMetadata{
			{ID: "list", Label: "List", RouteNames: []string{item.id + ".list"}},
			{ID: "details", Label: "Details", RouteNames: []string{item.id + ".details"}},
			{ID: "schema", Label: "Grid schema", RouteNames: []string{item.id + ".schema"}},
			{ID: "query", Label: "Query", RouteNames: []string{item.id + ".query"}},
		}
		if item.id == "employees" {
			actions = append(actions,
				gc.ActionMetadata{ID: "create", Label: "Create", RouteNames: []string{"employees.create"}},
				gc.ActionMetadata{ID: "edit", Label: "Edit", RouteNames: []string{"employees.edit"}},
				gc.ActionMetadata{ID: "delete", Label: "Delete", RouteNames: []string{"employees.delete"}},
				gc.ActionMetadata{ID: "department_options", Label: "Department options", RouteNames: []string{"employees.department_options"}},
				gc.ActionMetadata{ID: "project_options", Label: "Project options", RouteNames: []string{"employees.project_options"}})
		}
		d, err := gc.NewDescriptor(gc.Metadata{ID: item.id, Title: item.title, Subtitle: "Authenticated directory", SourceLanguage: "en", Actions: actions})
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}
