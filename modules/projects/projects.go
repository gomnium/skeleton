package projects

import (
	"errors"

	gc "github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/skeleton/internal/gridkit"
)

type ProjectController struct {
	Service *ProjectService
	Grid    *grid.Grid
}

func NewProjectController(service *ProjectService) (*ProjectController, error) {
	if service == nil || service.Client == nil {
		return nil, errors.New("project controller requires service")
	}
	return &ProjectController{Service: service}, nil
}
func (c *ProjectController) List(ctx *gc.Context) error   { return c.Grid.ListAction(ctx) }
func (c *ProjectController) Schema(ctx *gc.Context) error { return c.Grid.OperationSchemaAction(ctx) }
func (c *ProjectController) Query(ctx *gc.Context) error  { return c.Grid.QueryAction(ctx) }
func (c *ProjectController) Details(ctx *gc.Context) error {
	id, err := gridkit.RecordID(ctx)
	if err != nil {
		return err
	}
	data, err := c.Service.Details(ctx.Request.Context(), id)
	if err != nil {
		return gridkit.DetailError(err)
	}
	ctx.Writer.Header().Set("Cache-Control", "no-store")
	data["version"] = "1"
	return ctx.JSON(200, data)
}
