package models

import (
	"encoding/json"
	"time"

	"github.com/gomnium/gomnium/orm"
)

// Employee contains business data only. Salary requires explicit field authorization.
type Employee struct {
	orm.Model
	ID           int
	FirstName    string      `orm:"required;maxlen:80" json:"first_name"`
	LastName     string      `orm:"required;maxlen:80" json:"last_name"`
	Email        string      `orm:"required;unique;maxlen:254" json:"email"`
	BirthDate    *orm.Date   `json:"birth_date"`
	Status       string      `orm:"default:active" json:"status"`
	Salary       orm.Decimal `orm:"exposure:protected;min:0;default:0.00" json:"salary"`
	Skills       orm.Set     `orm:"default:[]" json:"skills"`
	CreatedAt    time.Time   `orm:"default:now;immutable" json:"created_at"`
	UpdatedAt    time.Time   `orm:"default:now" json:"updated_at"`
	DepartmentID *int        `json:"department_id"`
	Department   *Department `orm:"relation:belongsTo;ref:Employees;fk:DepartmentID" json:"department"`
	Projects     []*Project  `orm:"relation:manyToMany;ref:Employees" json:"projects"`
}

// MarshalJSON is intentionally a fixed public projection. Authorized interfaces
// use selected ORMRow values after server-side policy checks, never this method.
func (m Employee) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"id": m.ID, "first_name": m.FirstName, "last_name": m.LastName, "email": m.Email, "birth_date": m.BirthDate, "status": m.Status, "skills": m.Skills, "created_at": m.CreatedAt, "updated_at": m.UpdatedAt, "department_id": m.DepartmentID})
}
