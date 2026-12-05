package directory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/mail"
	"time"

	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/internal/gridkit"
	"github.com/gomnium/skeleton/models"
)

// EmployeeInput is an explicit PATCH/create DTO, separate from persistence.
// Raw nullable values preserve omission versus null. No ID, timestamps, roles,
// nested records, or private fields can be assigned.
type EmployeeInput struct {
	FirstName    *string         `json:"first_name,omitempty"`
	LastName     *string         `json:"last_name,omitempty"`
	Email        *string         `json:"email,omitempty"`
	Status       *string         `json:"status,omitempty"`
	Skills       *orm.Set        `json:"skills,omitempty"`
	Salary       json.RawMessage `json:"salary,omitempty"`
	BirthDate    json.RawMessage `json:"birth_date,omitempty"`
	DepartmentID json.RawMessage `json:"department_id,omitempty"`
	ProjectIDs   *[]int          `json:"project_ids,omitempty"`
}

func (s *EmployeeService) require(ctx context.Context, p auth.Principal, key string) error {
	if s.Authorizer == nil {
		return rbac.ErrDenied
	}
	ok, err := s.Authorizer.Check(ctx, p, key)
	if err != nil {
		return err
	}
	if !ok {
		return rbac.ErrDenied
	}
	return nil
}

func (s *EmployeeService) DetailsFor(ctx context.Context, p auth.Principal, id int) (map[string]any, error) {
	if err := s.require(ctx, p, "employees:read"); err != nil {
		return nil, err
	}
	if err := s.require(ctx, p, "employees.data:read"); err != nil {
		return nil, err
	}
	if s.Grid == nil {
		return nil, rbac.ErrDenied
	}
	err := s.Grid.AuthorizeField(ctx, p, "salary", grid.Read)
	if err != nil && !errors.Is(err, grid.ErrDenied) {
		return nil, err
	}
	salary := err == nil
	department, e := s.Authorizer.Check(ctx, p, "departments:read")
	if e != nil {
		return nil, e
	}
	projects, e := s.Authorizer.CheckAll(ctx, p, "projects:read", "projects.data:read")
	if e != nil {
		return nil, e
	}
	return s.details(ctx, id, salary, department, projects)
}

func (s *EmployeeService) Save(ctx context.Context, p auth.Principal, id int, in EmployeeInput) (int, error) {
	op, key := grid.UpdatePermission, "employees:update"
	if id == 0 {
		op, key = grid.CreatePermission, "employees:create"
	}
	if err := s.require(ctx, p, key); err != nil {
		return 0, err
	}
	if s.Grid == nil {
		return 0, rbac.ErrDenied
	}
	write, err := s.Grid.PrepareWrite(ctx, p, op, in)
	if err != nil {
		return 0, err
	}
	// Email syntax and positive directory IDs are application rules.
	if in.Email != nil {
		v, e := mail.ParseAddress(*in.Email)
		if e != nil || v.Address != *in.Email {
			return 0, gridkit.ErrValidation
		}
	}
	var salary orm.Decimal
	if len(in.Salary) > 0 && json.Unmarshal(in.Salary, &salary) != nil {
		return 0, gridkit.ErrValidation
	}
	var date *orm.Date
	if len(in.BirthDate) > 0 && json.Unmarshal(in.BirthDate, &date) != nil {
		return 0, gridkit.ErrValidation
	}
	var department *int
	if len(in.DepartmentID) > 0 && (json.Unmarshal(in.DepartmentID, &department) != nil || department != nil && *department < 1) {
		return 0, gridkit.ErrRelation
	}
	if in.ProjectIDs != nil {
		for _, v := range *in.ProjectIDs {
			if v < 1 {
				return 0, gridkit.ErrRelation
			}
		}
	}
	var result int
	err = s.Client.WithTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable}, func(tx *models.Client) error {
		m := models.Employee{}
		if id > 0 {
			var e error
			m, e = tx.QueryEmployee().Where(orm.Eq("ID", id)).First(ctx)
			if e != nil {
				return e
			}
		}
		current := m.ORMRow()
		if write.NeedsCurrent("projects") {
			n, err := tx.QueryProject().Where(orm.Has("Employees", orm.Eq("ID", id))).Count(ctx)
			if err != nil {
				return err
			}
			if n > 0 {
				current["projects"] = true
			}
		}
		if err := write.Validate(ctx, current, tx); err != nil {
			return err
		}
		changes := []string{}
		if in.FirstName != nil {
			m.FirstName = *in.FirstName
			changes = append(changes, "FirstName")
		}
		if in.LastName != nil {
			m.LastName = *in.LastName
			changes = append(changes, "LastName")
		}
		if in.Email != nil {
			m.Email = *in.Email
			changes = append(changes, "Email")
		}
		if in.Status != nil {
			m.Status = *in.Status
			changes = append(changes, "Status")
		}
		if in.Skills != nil {
			m.Skills = *in.Skills
			changes = append(changes, "Skills")
		}
		if len(in.Salary) > 0 {
			m.Salary = salary
			changes = append(changes, "Salary")
		}
		if len(in.BirthDate) > 0 {
			m.BirthDate = date
			changes = append(changes, "BirthDate")
		}
		if len(in.DepartmentID) > 0 {
			m.DepartmentID = department
			changes = append(changes, "DepartmentID")
		}
		var e error
		if id == 0 {
			e = m.Create(ctx, tx, changes...)
		} else {
			m.UpdatedAt = time.Now().UTC()
			changes = append(changes, "UpdatedAt")
			e = m.Update(ctx, tx, changes...)
		}
		if e != nil {
			return e
		}
		if in.ProjectIDs != nil {
			if e = m.ReplaceProjects(ctx, tx, (*in.ProjectIDs)...); e != nil {
				return e
			}
		}
		result = m.ID
		return nil
	})
	if err != nil {
		return 0, err
	}
	return result, nil
}
func (s *EmployeeService) Delete(ctx context.Context, p auth.Principal, id int) error {
	if err := s.require(ctx, p, "employees:delete"); err != nil {
		return err
	}
	return s.Client.WithTx(ctx, nil, func(tx *models.Client) error {
		m, err := tx.QueryEmployee().Where(orm.Eq("ID", id)).Select("ID").First(ctx)
		if err != nil {
			return err
		}
		return m.Delete(ctx, tx)
	})
}

// Decode through a method-free type so omitted values stay distinct from clears.
func (in *EmployeeInput) UnmarshalJSON(data []byte) error {
	type wire EmployeeInput
	return grid.DecodeInput(data, (*wire)(in))
}
