package directory

import (
	"errors"

	"github.com/gomnium/gomnium/auth/middleware/authentication"
	gc "github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/skeleton/internal/gridkit"
)

type EmployeeController struct {
	Service *EmployeeService
	Grid    *grid.Grid // Assigned once after binding finalization, before serving.
}

func NewEmployeeController(service *EmployeeService) (*EmployeeController, error) {
	if service == nil || service.Client == nil {
		return nil, errors.New("employee controller requires service")
	}
	return &EmployeeController{Service: service}, nil
}
func (c *EmployeeController) List(ctx *gc.Context) error   { return c.Grid.ListAction(ctx) }
func (c *EmployeeController) Schema(ctx *gc.Context) error { return c.Grid.OperationSchemaAction(ctx) }
func (c *EmployeeController) Query(ctx *gc.Context) error  { return c.Grid.QueryAction(ctx) }
func (c *EmployeeController) Details(ctx *gc.Context) error {
	id, err := gridkit.RecordID(ctx)
	if err != nil {
		return err
	}
	p, ok := authentication.From(ctx.Request)
	if !ok {
		return &gc.HTTPError{Status: 401, Code: "unauthenticated"}
	}
	data, err := c.Service.DetailsFor(ctx.Request.Context(), p, id)
	if err != nil {
		return gridkit.DetailError(err)
	}
	ctx.Writer.Header().Set("Cache-Control", "no-store")
	data["version"] = "1"
	return ctx.JSON(200, data)
}
func (c *EmployeeController) DepartmentOptions(ctx *gc.Context) error {
	return c.options(ctx, "department")
}
func (c *EmployeeController) ProjectOptions(ctx *gc.Context) error { return c.options(ctx, "projects") }
func (c *EmployeeController) options(ctx *gc.Context, field string) error {
	return c.Grid.OptionsAction(ctx, field)
}

func (c *EmployeeController) Create(ctx *gc.Context) error { return c.save(ctx, true) }
func (c *EmployeeController) Update(ctx *gc.Context) error { return c.save(ctx, false) }
func (c *EmployeeController) save(ctx *gc.Context, create bool) error {
	p, ok := authentication.From(ctx.Request)
	if !ok {
		return &gc.HTTPError{Status: 401, Code: "unauthenticated"}
	}
	id := 0
	var err error
	if !create {
		id, err = gridkit.RecordID(ctx)
		if err != nil {
			return err
		}
	}
	var in EmployeeInput
	if err = ctx.DecodeJSON(&in); err != nil {
		return err
	}
	id, err = c.Service.Save(ctx.Request.Context(), p, id, in)
	if err != nil {
		return gridkit.DetailError(err)
	}
	ctx.Writer.Header().Set("Cache-Control", "no-store")
	status := 200
	if create {
		status = 201
	}
	return ctx.JSON(status, map[string]any{"version": "1", "id": id})
}
func (c *EmployeeController) Delete(ctx *gc.Context) error {
	p, ok := authentication.From(ctx.Request)
	if !ok {
		return &gc.HTTPError{Status: 401, Code: "unauthenticated"}
	}
	id, err := gridkit.RecordID(ctx)
	if err != nil {
		return err
	}
	if err = c.Service.Delete(ctx.Request.Context(), p, id); err != nil {
		return gridkit.DetailError(err)
	}
	return ctx.NoContent(204)
}
