package migrations

import (
	"context"
	"database/sql"

	atlas "ariga.io/atlas/sql/migrate"
	"ariga.io/atlas/sql/postgres"
	"ariga.io/atlas/sql/schema"
	entsql "entgo.io/ent/dialect/sql"
	entschema "entgo.io/ent/dialect/sql/schema"
	generated "github.com/gomnium/skeleton/models/ent/migrate"
)

// InitialSQL compiles the native generated Ent schema into Atlas PostgreSQL DDL.
// StateReader queries only the target PostgreSQL version; no SQL is applied.
// A live driver can be used; offline generation supplies that single metadata row.
func InitialSQL(ctx context.Context, db *sql.DB) ([]byte, error) {
	converter, err := entschema.NewMigrate(entsql.OpenDB("postgres", db), entschema.WithSchemaName("public"))
	if err != nil {
		return nil, err
	}
	realm, err := converter.StateReader(generated.Tables...).ReadState(ctx)
	if err != nil {
		return nil, err
	}
	changes := make([]schema.Change, 0, len(realm.Schemas[0].Tables))
	for _, table := range realm.Schemas[0].Tables {
		changes = append(changes, &schema.AddTable{T: table})
	}
	plan, err := postgres.DefaultPlan.PlanChanges(ctx, "skeleton", changes, func(o *atlas.PlanOptions) { qualifier := "public"; o.SchemaQualifier = &qualifier })
	if err != nil {
		return nil, err
	}
	files, err := atlas.DefaultFormatter.Format(plan)
	if err != nil {
		return nil, err
	}
	var sql []byte
	for _, f := range files {
		sql = append(sql, f.Bytes()...)
	}
	return sql, nil
}
