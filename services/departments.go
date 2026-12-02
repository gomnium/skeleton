package services

import (
	"context"
	"errors"

	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/models"
)

type DepartmentService struct{ Client *models.Client }

func NewDepartmentService(client *models.Client) (*DepartmentService, error) {
	if client == nil || client.Client == nil {
		return nil, errors.New("department service requires ORM client")
	}
	return &DepartmentService{Client: client}, nil
}

func (s *DepartmentService) Details(ctx context.Context, id int) (map[string]any, error) {
	m, err := s.Client.QueryDepartment().Where(orm.Eq("ID", id)).Select("ID", "Name", "Description", "Active").First(ctx)
	if err != nil {
		return nil, err
	}
	out := m.ORMRow()
	out["employees"], err = employeeSummaries(ctx, s.Client.QueryEmployee().Where(orm.Eq("DepartmentID", id)))
	return out, err
}

func employeeSummaries(ctx context.Context, q *orm.Selection[models.Employee]) (map[string]any, error) {
	total, err := q.Count(ctx)
	if err != nil {
		return nil, err
	}
	items, err := q.Select("ID", "FirstName", "LastName", "Status").OrderBy(orm.Asc("ID")).Limit(100).All(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]map[string]any, 0, len(items))
	for i := range items {
		rows = append(rows, items[i].ORMRow())
	}
	return map[string]any{"items": rows, "total": total, "hasMore": total > len(rows)}, nil
}
