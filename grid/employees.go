package grid

import (
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/skeleton/models"
)

// Employees consumes generated native metadata; no field types are re-declared.
func Employees(pageSize int, client *models.Client, details, departmentOptions, projectOptions *controller.BoundAction, departments, projects *grid.Grid, policy grid.Policy, create, edit, deleteAction *controller.BoundAction) (*grid.Grid, error) {
	source, err := grid.Orm[models.Employee](client)
	if err != nil {
		return nil, err
	}
	return grid.New(grid.Config{
		ID: "employees", Title: "Employees", TitleKey: "grids.employees.title", Description: "Employee directory", PublicText: true,
		PageSize: pageSize, Identity: &grid.Identity{},
		Policy:  policy,
		Columns: []string{"first_name", "last_name", "email", "birth_date", "status", "skills", "department_id", "salary"},
		Fields: []grid.FieldOptions{
			{ID: "salary", Filterable: grid.Bool(true), Sortable: grid.Bool(true)},
			{ID: "id", Sortable: grid.Bool(false)},
			{ID: "last_name", Sortable: grid.Bool(true), Filterable: grid.Bool(true), Searchable: grid.Bool(true), DefaultSort: &grid.DefaultSort{Direction: grid.Asc, Priority: 1}},
			{ID: "first_name", Sortable: grid.Bool(true), Filterable: grid.Bool(true), Searchable: grid.Bool(true), DefaultSort: &grid.DefaultSort{Direction: grid.Asc, Priority: 2}},
			{ID: "birth_date", Filterable: grid.Bool(true)},
			{ID: "status", Filterable: grid.Bool(true)},
			{ID: "skills", Filterable: grid.Bool(true)},
		},
		Actions: []grid.Action{
			{ID: "create", LabelKey: "controllers.employees.actions.create", Placement: grid.Toolbar, Enabled: true, Binding: create, Route: "employees.create"},
			{ID: "edit", LabelKey: "controllers.employees.actions.edit", Placement: grid.RowPlacement, Enabled: true, Binding: edit, Route: "employees.edit"},
			{ID: "delete", LabelKey: "controllers.employees.actions.delete", Placement: grid.RowPlacement, Enabled: true, Binding: deleteAction, Route: "employees.delete"}, {ID: "details", LabelKey: "controllers.employees.actions.details", Placement: grid.RowPlacement, Enabled: true, Binding: details, Route: "employees.details"}},
		Relations: []grid.RelationOptions{
			{Field: "department", Target: departments, ValueField: "id", LabelField: "name", Binding: departmentOptions, Route: "employees.department_options"},
			{Field: "projects", Target: projects, ValueField: "id", LabelField: "name", Binding: projectOptions, Route: "employees.project_options"},
		},
	}, source)
}
