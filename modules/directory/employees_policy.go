package directory

import (
	"context"

	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/grid"
)

// EmployeeEditAvailability demonstrates an optional row business rule in the
// protected action regression fixture. The application grants administrators
// editing across statuses; metadata availability never replaces route security.
func EmployeeEditAvailability(ctx context.Context, _ auth.Principal, _ string, row grid.Row) (grid.Availability, error) {
	if err := ctx.Err(); err != nil {
		return grid.Availability{}, err
	}
	status, ok := row["status"].(string)
	return grid.Availability{Enabled: ok && status == "active"}, nil
}
