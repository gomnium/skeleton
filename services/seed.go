package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/models"
)

// Seed is an explicit development operation. One serializable Ent transaction
// makes repeat invocations idempotent and prevents partially populated fixtures.
// Existing scalar values are retained; demo project assignments are reconciled.
func Seed(ctx context.Context, client *models.Client) error {
	return client.WithTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable}, func(tx *models.Client) error {
		departments := []string{"Engineering", "Design", "Operations", "Finance", "People", "Sales", "Research", "Support"}
		departmentIDs := make([]int, len(departments))
		for i, name := range departments {
			m, err := tx.QueryDepartment().Where(orm.Eq("Name", name)).First(ctx)
			if errors.Is(err, orm.ErrNotFound) {
				description := name + " team"
				m = models.Department{Name: name, Description: &description, Active: i != 7}
				err = m.Create(ctx, tx, "Active")
			}
			if err != nil {
				return err
			}
			departmentIDs[i] = m.ID
		}
		projectIDs := make([]int, 20)
		for i := range projectIDs {
			name := fmt.Sprintf("Skeleton Project %02d", i+1)
			m, err := tx.QueryProject().Where(orm.Eq("Name", name)).First(ctx)
			if errors.Is(err, orm.ErrNotFound) {
				date, e := orm.ParseDate(fmt.Sprintf("2026-%02d-%02d", i%12+1, i%27+1))
				if e != nil {
					return e
				}
				budget, e := orm.ParseDecimal(fmt.Sprintf("%d.%02d", 10000+i*5000, i))
				if e != nil {
					return e
				}
				description := "A repeatable Gomnium integration project"
				m = models.Project{Name: name, Description: &description, Status: []string{"planned", "active", "completed", "archived"}[i%4], StartDate: &date, Budget: budget}
				if i%5 == 0 {
					m.Description = nil
				}
				err = m.Create(ctx, tx)
			}
			if err != nil {
				return err
			}
			projectIDs[i] = m.ID
		}
		first := []string{"Anna", "Ben", "Clara", "David", "Elena", "Felix", "Grace", "Hugo", "Iris", "Jonas"}
		last := []string{"Bauer", "Smith", "Huber", "Novak", "Meyer"}
		for i := range 100 {
			email := fmt.Sprintf("employee%03d@example.test", i+1)
			m, err := tx.QueryEmployee().Where(orm.Eq("Email", email)).First(ctx)
			if errors.Is(err, orm.ErrNotFound) {
				date, e := orm.ParseDate(fmt.Sprintf("%04d-%02d-%02d", 1975+i%30, i%12+1, i%27+1))
				if e != nil {
					return e
				}
				salary, e := orm.ParseDecimal(fmt.Sprintf("%d.%02d", 30000+i*733, i%100))
				if e != nil {
					return e
				}
				skillValues := [][]string{{"go", "sql"}, {"python"}, {"design", "management"}, {"sql"}, {}}
				skills, e := orm.NewSet(skillValues[i%len(skillValues)]...)
				if e != nil {
					return e
				}
				departmentID := departmentIDs[i%len(departmentIDs)]
				m = models.Employee{FirstName: first[i%10], LastName: last[(i/3)%5], Email: email, BirthDate: &date,
					Status: []string{"active", "active", "active", "inactive", "archived"}[i%5], Salary: salary, Skills: skills,
					DepartmentID: &departmentID, CreatedAt: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
				if i%11 == 0 {
					m.BirthDate = nil
				}
				if i%17 == 0 {
					m.DepartmentID = nil
				}
				err = m.Create(ctx, tx)
			}
			if err != nil {
				return err
			}
			if err = m.ReplaceProjects(ctx, tx, projectIDs[i%20], projectIDs[(i+7)%20]); err != nil {
				return err
			}
		}
		return nil
	})
}
