package grid

import (
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/skeleton/models"
)

func Departments(pageSize int, client *models.Client, details *controller.BoundAction, policy grid.Policy) (*grid.Grid, error) {
	source, err := grid.Orm[models.Department](client)
	if err != nil {
		return nil, err
	}
	return grid.New(grid.Config{
		ID: "departments", Title: "Departments", TitleKey: "grids.departments.title", Description: "Teams across the organization", PublicText: true,
		PageSize: pageSize, Identity: &grid.Identity{},
		Policy:  policy,
		Columns: []string{"name", "active", "description"},
		Fields: []grid.FieldOptions{
			{ID: "id", Sortable: grid.Bool(false)},
			{ID: "name", DefaultSort: &grid.DefaultSort{Direction: grid.Asc, Priority: 1}, Searchable: grid.Bool(true)},
			{ID: "description", Sortable: grid.Bool(false)},
		},
		Actions: []grid.Action{{ID: "details", LabelKey: "controllers.departments.actions.details", Placement: grid.RowPlacement, Enabled: true, Binding: details, Route: "departments.details"}},
	}, source)
}
