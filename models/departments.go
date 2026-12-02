package models

import "github.com/gomnium/gomnium/orm"

type Department struct {
	orm.Model
	ID          int
	Name        string      `orm:"required;unique;maxlen:120" json:"name"`
	Description *string     `json:"description"`
	Active      bool        `orm:"default:true" json:"active"`
	Employees   []*Employee `orm:"relation:hasMany;ref:Department" json:"employees"`
}
