package services

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/models"
)

var (
	ErrValidation = errors.New("invalid employee fields")
	ErrRelation   = errors.New("invalid employee relation")
)

// EmployeeInput is an explicit PATCH/create DTO, separate from persistence.
// Raw nullable values preserve omission versus null. No ID, timestamps, roles,
// nested records, or private fields can be assigned.
type EmployeeInput struct {
	FirstName    *string         `json:"first_name"`
	LastName     *string         `json:"last_name"`
	Email        *string         `json:"email"`
	Status       *string         `json:"status"`
	Skills       *orm.Set        `json:"skills"`
	Salary       json.RawMessage `json:"salary"`
	BirthDate    json.RawMessage `json:"birth_date"`
	DepartmentID json.RawMessage `json:"department_id"`
	ProjectIDs   *[]int          `json:"project_ids"`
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
	department, e := s.Authorizer.CheckAll(ctx, p, "departments:read", "departments.data:read")
	if e != nil {
		return nil, e
	}
	projects, e := s.Authorizer.CheckAll(ctx, p, "projects:read", "projects.data:read")
	if e != nil {
		return nil, e
	}
	return s.details(ctx, id, salary, department, projects)
}

func (in EmployeeInput) fields() []string {
	out := []string{}
	for _, v := range []struct {
		name string
		set  bool
	}{
		{"first_name", in.FirstName != nil}, {"last_name", in.LastName != nil}, {"email", in.Email != nil}, {"status", in.Status != nil}, {"skills", in.Skills != nil}, {"salary", len(in.Salary) > 0}, {"birth_date", len(in.BirthDate) > 0}, {"department_id", len(in.DepartmentID) > 0}, {"projects", in.ProjectIDs != nil},
	} {
		if v.set {
			out = append(out, v.name)
		}
	}
	return out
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
	fields := in.fields()
	if len(fields) == 0 {
		return 0, ErrValidation
	}
	for _, f := range fields {
		if f == "projects" {
			if err := s.require(ctx, p, "employees.projects:"+string(op)); err != nil {
				return 0, err
			}
			continue
		}
		if err := s.Grid.AuthorizeField(ctx, p, f, op); err != nil {
			return 0, err
		}
	}
	// Validate before opening the data transaction; never report submitted values.
	if id == 0 && (in.FirstName == nil || in.LastName == nil || in.Email == nil) {
		return 0, ErrValidation
	}
	for _, v := range []*string{in.FirstName, in.LastName} {
		if v != nil && (strings.TrimSpace(*v) == "" || len(*v) > 80) {
			return 0, ErrValidation
		}
	}
	if in.Email != nil {
		v, e := mail.ParseAddress(*in.Email)
		if e != nil || v.Address != *in.Email || len(*in.Email) > 254 {
			return 0, ErrValidation
		}
	}
	if in.Status != nil && orm.ValidateEnum(*in.Status, []string{"active", "inactive", "archived"}) != nil {
		return 0, ErrValidation
	}
	if in.Skills != nil && orm.ValidateSet(string(*in.Skills), []string{"go", "sql", "python", "design", "management"}, 0, 5) != nil {
		return 0, ErrValidation
	}
	var salary orm.Decimal
	if len(in.Salary) > 0 {
		if json.Unmarshal(in.Salary, &salary) != nil || orm.ValidateDecimalRange(string(salary), 12, 2, "0", "") != nil {
			return 0, ErrValidation
		}
	}
	var date *orm.Date
	if len(in.BirthDate) > 0 {
		if json.Unmarshal(in.BirthDate, &date) != nil {
			return 0, ErrValidation
		}
	}
	var department *int
	if len(in.DepartmentID) > 0 {
		if json.Unmarshal(in.DepartmentID, &department) != nil || department != nil && *department < 1 {
			return 0, ErrRelation
		}
	}
	if in.ProjectIDs != nil {
		if len(*in.ProjectIDs) > 100 {
			return 0, ErrRelation
		}
		seen := map[int]bool{}
		for _, v := range *in.ProjectIDs {
			if v < 1 || seen[v] {
				return 0, ErrRelation
			}
			seen[v] = true
		}
	}
	requirements, err := s.Grid.RoleRequirements(ctx, p)
	if err != nil {
		return 0, err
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
		if department != nil {
			n, e := tx.QueryDepartment().Where(orm.Eq("ID", *department)).Count(ctx)
			if e != nil {
				return e
			}
			if n != 1 {
				return ErrRelation
			}
		}
		if in.ProjectIDs != nil && len(*in.ProjectIDs) > 0 {
			n, e := tx.QueryProject().Where(orm.In("ID", intValues(*in.ProjectIDs)...)).Count(ctx)
			if e != nil {
				return e
			}
			if n != len(*in.ProjectIDs) {
				return ErrRelation
			}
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
		if len(requirements) > 0 {
			values := m.ORMRow()
			// ORMRow includes loaded columns on PATCH. Overlay explicitly supplied
			// values for both new and existing records, preserving null and [].
			raw, err := json.Marshal(in)
			if err != nil {
				return err
			}
			var body map[string]json.RawMessage
			if err = json.Unmarshal(raw, &body); err != nil {
				return err
			}
			for _, field := range fields {
				if field == "projects" {
					values[field] = body["project_ids"]
				} else {
					values[field] = body[field]
				}
			}
			values["department"] = values["department_id"]
			if requirements["projects"].Update && id != 0 && in.ProjectIDs == nil {
				count, err := tx.QueryProject().Where(orm.Has("Employees", orm.Eq("ID", id))).Count(ctx)
				if err != nil {
					return err
				}
				if count > 0 {
					values["projects"] = true
				}
			}
			if err := grid.ValidateRequired(requirements, op, values); err != nil {
				return err
			}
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
func intValues(ids []int) []any {
	out := make([]any, len(ids))
	for i, v := range ids {
		out[i] = v
	}
	return out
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

// UnmarshalJSON preserves strict DTO decoding even with custom null validation.
func (in *EmployeeInput) UnmarshalJSON(data []byte) error {
	type wire EmployeeInput
	var value wire
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for key, raw := range fields {
		switch strings.ToLower(key) {
		case "first_name", "last_name", "email", "status", "skills", "project_ids":
			if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
				return ErrValidation
			}
		}
	}
	*in = EmployeeInput(value)
	return nil
}
