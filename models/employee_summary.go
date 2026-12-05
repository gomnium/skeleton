package models

import (
	"context"

	"github.com/gomnium/gomnium/orm"
)

func EmployeeSummaries(ctx context.Context, q *orm.Selection[Employee]) (map[string]any, error) {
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
