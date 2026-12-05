package projects

import (
	"context"
	"errors"

	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/models"
)

type ProjectService struct{ Client *models.Client }

func NewProjectService(client *models.Client) (*ProjectService, error) {
	if client == nil || client.Client == nil {
		return nil, errors.New("project service requires ORM client")
	}
	return &ProjectService{Client: client}, nil
}

func (s *ProjectService) Details(ctx context.Context, id int) (map[string]any, error) {
	m, err := s.Client.QueryProject().Where(orm.Eq("ID", id)).Select("ID", "Name", "Description", "Status", "StartDate", "Budget", "CreatedAt").First(ctx)
	if err != nil {
		return nil, err
	}
	out := m.ORMRow()
	out["employees"], err = models.EmployeeSummaries(ctx, s.Client.QueryEmployee().Where(orm.Has("Projects", orm.Eq("ID", id))))
	return out, err
}
