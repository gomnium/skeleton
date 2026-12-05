package tests

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/skeleton/modules/directory"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestEmployeeDatabaseErrorsAreSafeAndNeverRetried(t *testing.T) {
	for _, tc := range []struct {
		state, code string
		status      int
	}{
		{"40001", "serialization_conflict", 409}, {"40P01", "deadlock_conflict", 409},
		{"23505", "unique_conflict", 409}, {"23503", "invalid_relation", 422},
		{"08006", "internal_error", 500},
	} {
		for _, stage := range []string{"begin", "insert", "commit", "delete"} {
			t.Run(tc.state+"/"+stage, func(t *testing.T) {
				b, mock := mockBackend(t)
				failure := fmt.Errorf("driver wrapper: %w", &pgconn.PgError{Code: tc.state, Message: "private salary password SQL secret"})
				method, path, body := "POST", "/api/employees/grid/create", `{"first_name":"New","last_name":"Person","email":"new@example.test"}`
				if stage == "begin" {
					mock.ExpectBegin().WillReturnError(failure)
				} else {
					mock.ExpectBegin()
					switch stage {
					case "insert":
						mock.ExpectQuery(`INSERT INTO "employees"`).WillReturnError(failure)
						mock.ExpectRollback()
					case "commit":
						mock.ExpectQuery(`INSERT INTO "employees"`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(201))
						mock.ExpectCommit().WillReturnError(failure)
					case "delete":
						method, path, body = "DELETE", "/api/employees/grid/record/id/201", ""
						mock.ExpectQuery(`SELECT .*employees.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(201))
						mock.ExpectExec(`DELETE FROM "employees"`).WillReturnError(failure)
						mock.ExpectRollback()
					}
				}
				w := requestAs(b, "administrator", method, path, body)
				if w.Code != tc.status || tc.status != 500 && !strings.Contains(w.Body.String(), tc.code) || strings.Contains(w.Body.String(), "private") || strings.Contains(w.Body.String(), tc.state) {
					t.Fatal(w.Code, w.Body.String())
				}
			})
		}
	}
}

func TestEmployeeMutationHonorsContextCancellation(t *testing.T) {
	b, _ := mockBackend(t)
	service, err := directory.NewEmployeeService(b.Client)
	check(t, err)
	service.Grid = b.Employees
	service.Authorizer, err = rbac.New(testPermissions{})
	check(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	name, email := "Name", "name@example.test"
	_, err = service.Save(ctx, testPrincipal(t, "administrator"), 0, directory.EmployeeInput{FirstName: &name, LastName: &name, Email: &email})
	if !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation lost", err)
	}
	if err = service.Delete(ctx, testPrincipal(t, "administrator"), 1); !errors.Is(err, context.Canceled) {
		t.Fatal("delete cancellation lost", err)
	}
}
