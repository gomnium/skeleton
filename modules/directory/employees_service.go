package directory

import (
	"context"
	"errors"

	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/models"
)

type EmployeeService struct {
	Client     *models.Client
	Authorizer *rbac.Authorizer
	Grid       *grid.Grid
}

// details selects a fixed scalar projection; only DetailsFor may authorize Salary.
func (s *EmployeeService) details(ctx context.Context, id int, salary, departmentAllowed, projectsAllowed bool) (map[string]any, error) {
	fields := []string{"ID", "FirstName", "LastName", "Email", "BirthDate", "Status", "Skills", "CreatedAt", "UpdatedAt", "DepartmentID"}
	if salary {
		fields = append(fields, "Salary")
	}
	m, err := s.Client.QueryEmployee().Where(orm.Eq("ID", id)).Select(fields...).First(ctx)
	if err != nil {
		return nil, err
	}
	out := m.ORMRow()
	if departmentAllowed {
		out["department"] = nil
	}
	if departmentAllowed && m.DepartmentID != nil {
		department, e := s.Client.QueryDepartment().Where(orm.Eq("ID", *m.DepartmentID)).Select("ID", "Name").First(ctx)
		if e != nil {
			return nil, e
		}
		out["department"] = department.ORMRow()
	}
	if !projectsAllowed {
		return out, nil
	}
	projects := s.Client.QueryProject().Where(orm.Has("Employees", orm.Eq("ID", id)))
	total, err := projects.Count(ctx)
	if err != nil {
		return nil, err
	}
	items, err := projects.Select("ID", "Name", "Status").OrderBy(orm.Asc("ID")).Limit(100).All(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]map[string]any, 0, len(items))
	for i := range items {
		rows = append(rows, items[i].ORMRow())
	}
	out["projects"] = map[string]any{"items": rows, "total": total, "hasMore": total > len(rows)}
	return out, nil
}

func NewEmployeeService(client *models.Client) (*EmployeeService, error) {
	if client == nil || client.Client == nil {
		return nil, errors.New("employee service requires ORM client")
	}
	return &EmployeeService{Client: client}, nil
}
