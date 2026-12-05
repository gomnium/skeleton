package directory

import (
	"errors"

	gc "github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/skeleton/internal/gridkit"
)

type DepartmentController struct {
	Service *DepartmentService
	Grid    *grid.Grid
}

func NewDepartmentController(service *DepartmentService) (*DepartmentController, error) {
	if service == nil || service.Client == nil {
		return nil, errors.New("department controller requires service")
	}
	return &DepartmentController{Service: service}, nil
}
func (c *DepartmentController) List(ctx *gc.Context) error { return c.Grid.ListAction(ctx) }
func (c *DepartmentController) Schema(ctx *gc.Context) error {
	return c.Grid.OperationSchemaAction(ctx)
}
func (c *DepartmentController) Query(ctx *gc.Context) error { return c.Grid.QueryAction(ctx) }
func (c *DepartmentController) Details(ctx *gc.Context) error {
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
