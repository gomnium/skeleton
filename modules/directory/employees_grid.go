package directory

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
	inputs := []string{"first_name", "last_name", "email", "birth_date", "salary", "status", "skills", "department", "projects"}
	return grid.New(grid.Config{
		ID: "employees", Title: "Employees", TitleKey: "grids.employees.title", Description: "Employee directory", PublicText: true,
		WriteFields: inputs, RequiredInputs: inputs,
		PageSize: pageSize, Identity: &grid.Identity{},
		Policy:  policy,
		Columns: []string{"first_name", "last_name", "email", "birth_date", "status", "skills", "department_id", "salary"},
		Fields: []grid.FieldOptions{
			{ID: "salary", Filterable: grid.Bool(true), Sortable: grid.Bool(true)},
			{ID: "id", Sortable: grid.Bool(false)},
			{ID: "last_name", Sortable: grid.Bool(true), Filterable: grid.Bool(true), Searchable: grid.Bool(true)},
			{ID: "first_name", Sortable: grid.Bool(true), Filterable: grid.Bool(true), Searchable: grid.Bool(true)},
			{ID: "email", Component: "email"},
			{ID: "birth_date", Filterable: grid.Bool(true)},
			{ID: "status", Filterable: grid.Bool(true)},
			{ID: "skills", Filterable: grid.Bool(true)},
		},
		Actions: []grid.Action{
			{ID: "create", LabelKey: "actions.create", Placement: grid.Toolbar, Enabled: true, Binding: create, Route: "employees.create"},
			{ID: "edit", LabelKey: "actions.edit", Placement: grid.RowPlacement, Enabled: true, Binding: edit, Route: "employees.edit"},
			{ID: "delete", LabelKey: "actions.delete", Placement: grid.RowPlacement, Enabled: true, Binding: deleteAction, Route: "employees.delete"}, {ID: "details", LabelKey: "actions.details", Placement: grid.RowPlacement, Enabled: true, Binding: details, Route: "employees.details"}},
		Relations: []grid.RelationOptions{
			{Field: "department", Assignment: &grid.RelationAssignment{Input: "department_id", Create: true, Update: true}, Target: departments, ValueField: "id", LabelField: "name", Binding: departmentOptions, Route: "employees.department_options"},
			{Field: "projects", Assignment: &grid.RelationAssignment{Input: "project_ids", Create: true, Update: true}, Target: projects, ValueField: "id", LabelField: "name", Binding: projectOptions, Route: "employees.project_options"},
		},
	}, source)
}
