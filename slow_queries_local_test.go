//go:build localreview

package main

import (
	"io"
	"testing"

	"github.com/gomnium/gomnium/server"
)

// Run against the launcher's private pool. No application records are changed.
func TestPostgresSlowQueries(t *testing.T) {
	cfg, err := loadConfig("config/config.json")
	must(t, err)
	useTestAssets(t, &cfg)
	cfg.Database.Connections["main"].Options["slow_query_threshold"] = "5ms"
	app, err := server.New(server.Options{Config: cfg, Output: io.Discard, LogOutput: io.Discard})
	must(t, err)
	must(t, app.Init(t.Context()))
	defer app.Shutdown(t.Context())
	db, err := app.Database("main")
	must(t, err)
	const statement = "SELECT pg_sleep($1)"
	_, err = db.ExecContext(t.Context(), statement, 0.025)
	must(t, err)
	summary, details := app.SlowQueries("main", false), app.SlowQueries("main", true)
	if summary == nil || summary.Count == 0 || len(summary.Recent) != 0 || details == nil || details.ThresholdMs != 5 {
		t.Fatal("missing or unsafe slow query summary")
	}
	for _, q := range details.Recent {
		if q.SQL == statement && q.DurationMs > 5 && !q.Failed {
			return
		}
	}
	t.Fatal("PostgreSQL query was not captured")
}
