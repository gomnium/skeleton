//go:build ignore

// This initial-history tool runs offline, using only PostgreSQL 18 type metadata.
// It cannot execute database queries beyond the expected version query.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	atlas "ariga.io/atlas/sql/migrate"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gomnium/skeleton/migrations"
)

func run(check bool) error {
	db, mock, err := sqlmock.New()
	if err != nil {
		return err
	}
	defer db.Close()
	mock.ExpectQuery("SHOW server_version_num").WillReturnRows(sqlmock.NewRows([]string{"server_version_num"}).AddRow("180000"))
	desired, err := migrations.InitialSQL(context.Background(), db)
	if err != nil {
		return err
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		return err
	}
	const path = "migrations/00001_initial.sql"
	actual, err := os.ReadFile(path)
	if err == nil {
		if !bytes.Equal(actual, desired) {
			return errors.New("initial history differs from generated Ent schema; author a reviewed forward migration instead of rewriting history")
		}
	} else if !check && errors.Is(err, os.ErrNotExist) {
		if err = os.WriteFile(path, desired, 0644); err != nil {
			return err
		}
	} else {
		return err
	}
	dir, err := atlas.NewLocalDir("migrations")
	if err != nil {
		return err
	}
	if check {
		return atlas.Validate(dir)
	}
	// Existing SQL is never overwritten. Checksum only this initial, unreleased history.
	sum, err := dir.Checksum()
	if err != nil {
		return err
	}
	return atlas.WriteSumFile(dir, sum)
}
func main() {
	check := flag.Bool("check", false, "verify generated initial DDL and Atlas checksum")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
