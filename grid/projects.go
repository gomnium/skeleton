package grid

import (
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/skeleton/models"
)

func Projects(pageSize int, client *models.Client, details *controller.BoundAction, policy grid.Policy) (*grid.Grid, error) {
	source, err := grid.Orm[models.Project](client)
	if err != nil {
		return nil, err
	}
	var actions []grid.Action
	if details != nil {
		actions = []grid.Action{{ID: "details", LabelKey: "controllers.projects.actions.details", Placement: grid.RowPlacement, Enabled: true, Binding: details, Route: "projects.details"}}
	}
	return grid.New(grid.Config{
		RowActionsPosition: "left",
		ID:                 "projects", Title: "Projects", TitleKey: "grids.projects.title", Description: "Project portfolio", PublicText: true,
		PageSize: pageSize, Identity: &grid.Identity{},
		Policy:  policy,
		Columns: []string{"name", "status", "start_date", "budget"},
		Fields: []grid.FieldOptions{
			{ID: "id", Sortable: grid.Bool(false)},
			{ID: "name", DefaultSort: &grid.DefaultSort{Direction: grid.Asc, Priority: 1}, Searchable: grid.Bool(true)},
			{ID: "description", Sortable: grid.Bool(false)},
		},
		Actions: actions,
	}, source)
}
