package models

import (
	"time"

	"github.com/gomnium/gomnium/orm"
)

type Project struct {
	orm.Model
	ID          int
	Name        string      `orm:"required;maxlen:160" json:"name"`
	Description *string     `json:"description"`
	Status      string      `orm:"default:planned" json:"status"`
	StartDate   *orm.Date   `json:"start_date"`
	Budget      orm.Decimal `orm:"min:0;default:0.00" json:"budget"`
	CreatedAt   time.Time   `orm:"default:now;immutable" json:"created_at"`
	Employees   []*Employee `orm:"relation:manyToMany;ref:Projects" json:"employees"`
}
