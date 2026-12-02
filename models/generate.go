//go:build ignore

// Run from the application root: go run models/generate.go [-check].
package main

import (
	"flag"
	"log"

	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/gomnium/orm/generate"
)

func main() {
	check := flag.Bool("check", false, "compare all generated artifacts without publishing")
	flag.Parse()
	opts := generate.Options{
		Source: "models", SchemaTarget: "models/schema", EntTarget: "models/ent",
		EntPackage: "github.com/gomnium/skeleton/models/ent", Output: "models/orm_gen.go",
		Metadata: map[string]generate.ModelMetadata{
			"Employee": {
				Localization: &generate.ModelLocalization{ID: "employee", Language: "en", Title: "Employee", DiscoverFields: true},
				Fields: map[string]generate.FieldMetadata{
					"Status":    {Type: orm.TypeEnum, Values: []string{"active", "inactive", "archived"}},
					"Skills":    {Values: []string{"go", "sql", "python", "design", "management"}},
					"Salary":    {Precision: 12, Scale: 2},
					"CreatedAt": {Type: orm.TypeDateTime}, "UpdatedAt": {Type: orm.TypeDateTime},
				},
			},
			"Department": {
				Localization: &generate.ModelLocalization{ID: "department", Language: "en", Title: "Department", DiscoverFields: true},
				Fields:       map[string]generate.FieldMetadata{"Description": {Type: orm.TypeText}},
			},
			"Project": {
				Localization: &generate.ModelLocalization{ID: "project", Language: "en", Title: "Project", DiscoverFields: true},
				Fields: map[string]generate.FieldMetadata{
					"Description": {Type: orm.TypeText},
					"Status":      {Type: orm.TypeEnum, Values: []string{"planned", "active", "completed", "archived"}},
					"Budget":      {Precision: 14, Scale: 2}, "CreatedAt": {Type: orm.TypeDateTime},
				},
			},
		},
	}
	var err error
	if *check {
		err = generate.Check(opts)
	} else {
		err = generate.Generate(opts)
	}
	if err != nil {
		log.Fatal(err)
	}
}
