package tests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/orm"
	"github.com/gomnium/skeleton/models"
	"github.com/gomnium/skeleton/services"
)

func requestAs(b backend, role, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Test-Actor", role)
	w := httptest.NewRecorder()
	b.Handler.ServeHTTP(w, r)
	return w
}
func TestRoleMatrixAndHiddenOperationEnforcement(t *testing.T) {
	b, _ := mockBackend(t)
	for _, role := range []string{"guest", "employee", "manager", "administrator"} {
		t.Run(role, func(t *testing.T) {
			w := requestAs(b, role, "GET", "/api/grids/employees/schema", "")
			if role == "guest" {
				if w.Code != 401 {
					t.Fatal(w.Code)
				}
				return
			}
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			var schema grid.Schema
			check(t, json.Unmarshal(w.Body.Bytes(), &schema))
			hasSalary := false
			for _, f := range schema.Fields {
				if f.ID == "salary" {
					hasSalary = true
				}
			}
			if hasSalary != (role != "employee") {
				t.Fatal("salary visibility", role, hasSalary)
			}
			actions := map[string]bool{}
			for _, a := range schema.Actions {
				actions[a.ID] = a.Enabled
			}
			if !actions["details"] || actions["create"] != (role == "administrator") || actions["edit"] != (role == "administrator") || actions["delete"] != (role == "administrator") {
				t.Fatal(actions)
			}
			if role != "administrator" {
				for _, v := range []struct{ method, path string }{{"POST", "/api/employees"}, {"PATCH", "/api/employees/1"}, {"DELETE", "/api/employees/1"}} {
					w = requestAs(b, role, v.method, v.path, `{"salary":"100.00"}`)
					if w.Code != 403 {
						t.Fatal(v, w.Code, w.Body.String())
					}
				}
			}
		})
	}
	for _, path := range []string{"/api/employees", "/api/employees/1", "/api/grids/employees/schema"} {
		w := requestAs(b, "guest", "GET", path+"?role=administrator&user=administrator", "")
		if w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
}
func TestProtectedFieldOperations(t *testing.T) {
	b, _ := mockBackend(t)
	for _, role := range []string{"employee", "manager", "administrator"} {
		p := testPrincipal(t, role)
		for _, op := range []grid.Operation{grid.Read, grid.CreatePermission, grid.UpdatePermission, grid.FilterPermission, grid.SortPermission, grid.ExportPermission, grid.OptionsPermission} {
			err := b.Employees.AuthorizeField(t.Context(), p, "salary", op)
			want := role == "administrator" && op != grid.ExportPermission && op != grid.OptionsPermission || role == "manager" && op == grid.Read
			if (err == nil) != want {
				t.Fatalf("%s salary %s: %v", role, op, err)
			}
		}
		for _, field := range []string{"password", "private_memo", "unknown"} {
			if err := b.Employees.AuthorizeField(t.Context(), p, field, grid.Read); !errors.Is(err, grid.ErrDenied) {
				t.Fatal(field, err)
			}
		}
	}
	if err := b.Employees.AuthorizeField(t.Context(), auth.Principal{}, "salary", grid.Read); !errors.Is(err, grid.ErrDenied) {
		t.Fatal(err)
	}
	for _, role := range []string{"employee", "manager"} {
		for _, body := range []string{`{"sort":[{"field":"salary","direction":"asc"}]}`, `{"filters":{"field":"salary","operator":"gte","value":"1.00"}}`} {
			w := requestAs(b, role, "POST", "/api/grids/employees/query", body)
			if w.Code != 400 && w.Code != 403 {
				t.Fatal(w.Code, w.Body.String())
			}
			if strings.Contains(w.Body.String(), "salary") {
				t.Fatal("field error disclosure", w.Body.String())
			}
		}
	}
}
func TestAuthorizedSalaryGridAndFilterSort(t *testing.T) {
	b, mock := mockBackend(t)
	mock.ExpectQuery(`SELECT COUNT.*salary.*>=`).WithArgs("100.00").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT .*salary.*ORDER BY .*salary.*DESC.*LIMIT 11`).WithArgs("100.00").WillReturnRows(sqlmock.NewRows([]string{"id", "first_name", "last_name", "email", "birth_date", "status", "skills", "department_id", "salary"}).AddRow(1, "Anna", "Bauer", "anna@example.test", nil, "active", `[]`, nil, "12345.67"))
	w := requestAs(b, "administrator", "POST", "/api/grids/employees/query", `{"sort":[{"field":"salary","direction":"desc"}],"filters":{"field":"salary","operator":"gte","value":"100.00"}}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"salary":"12345.67"`) {
		t.Fatal(w.Code, w.Body.String())
	}
}
func TestManagerDetailsReadSalaryAndSafeModelJSON(t *testing.T) {
	b, mock := mockBackend(t)
	now := time.Now()
	mock.ExpectQuery(`SELECT .*salary.*employees.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id", "first_name", "last_name", "email", "status", "salary", "skills", "created_at", "updated_at"}).AddRow(1, "Anna", "Bauer", "anna@example.test", "active", "900.01", `[]`, now, now))
	mock.ExpectQuery(`SELECT COUNT.*projects`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT .*projects.*LIMIT 100`).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "status"}))
	w := requestAs(b, "manager", "GET", "/api/employees/1", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"salary":"900.01"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	salary, err := orm.ParseDecimal("999.99")
	check(t, err)
	data, err := json.Marshal(models.Employee{Salary: salary, Skills: orm.Set(`[]`)})
	check(t, err)
	if strings.Contains(string(data), "salary") || strings.Contains(string(data), "999.99") {
		t.Fatal(string(data))
	}
}
func TestEmployeeDTOValidationAndMassAssignment(t *testing.T) {
	b, _ := mockBackend(t)
	for _, body := range []string{`{"id":7}`, `{"roles":["administrator"]}`, `{"created_at":"2026-01-01T00:00:00Z"}`, `{"department":{"id":1}}`, `{"password":"secret"}`, `{"private_memo":"x"}`} {
		w := requestAs(b, "administrator", "POST", "/api/employees", body)
		if w.Code != 400 {
			t.Fatal(body, w.Code, w.Body.String())
		}
	}
	for _, body := range []string{`{}`, `{"first_name":"","last_name":"B","email":"a@example.test"}`, `{"first_name":"A","last_name":"B","email":"invalid"}`, `{"first_name":"A","last_name":"B","email":"a@example.test","status":"deleted"}`, `{"first_name":"A","last_name":"B","email":"a@example.test","salary":"-1.00"}`, `{"first_name":"A","last_name":"B","email":"a@example.test","salary":null}`, `{"first_name":"A","last_name":"B","email":"a@example.test","salary":12}`, `{"first_name":"A","last_name":"B","email":"a@example.test","skills":["private"]}`} {
		w := requestAs(b, "administrator", "POST", "/api/employees", body)
		if w.Code != 422 && w.Code != 400 {
			t.Fatal(body, w.Code, w.Body.String())
		}
	}
	for _, body := range []string{`{"department_id":0}`, `{"project_ids":[1,1]}`, `{"project_ids":[-1]}`} {
		w := requestAs(b, "administrator", "PATCH", "/api/employees/1", body)
		if w.Code != 422 {
			t.Fatal(body, w.Code, w.Body.String())
		}
	}
}
func TestEmployeeCreateDeleteAndRollback(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		b, mock := mockBackend(t)
		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "employees"`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(201))
		mock.ExpectCommit()
		w := requestAs(b, "administrator", "POST", "/api/employees", `{"first_name":"New","last_name":"Person","email":"new@example.test","salary":"50000.01"}`)
		if w.Code != 201 || !strings.Contains(w.Body.String(), `"id":201`) {
			t.Fatal(w.Code, w.Body.String())
		}
	})
	t.Run("delete", func(t *testing.T) {
		b, mock := mockBackend(t)
		mock.ExpectBegin()
		mock.ExpectQuery(`SELECT .*employees.*WHERE`).WithArgs(201).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(201))
		mock.ExpectExec(`DELETE FROM "employees"`).WithArgs(201).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		w := requestAs(b, "administrator", "DELETE", "/api/employees/201", "")
		if w.Code != 204 {
			t.Fatal(w.Code, w.Body.String())
		}
	})
	for _, failure := range []string{"insert", "commit", "relation", "missing", "begin"} {
		t.Run(failure, func(t *testing.T) {
			b, mock := mockBackend(t)
			body := `{"first_name":"New","last_name":"Person","email":"new@example.test"}`
			method, path := "POST", "/api/employees"
			want := 500
			if failure == "begin" {
				mock.ExpectBegin().WillReturnError(errors.New("private failure"))
			} else {
				mock.ExpectBegin()
				switch failure {
				case "relation":
					body = `{"first_name":"New","last_name":"Person","email":"new@example.test","department_id":999}`
					mock.ExpectQuery(`SELECT COUNT.*departments`).WithArgs(999).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
					mock.ExpectRollback()
					want = 422
				case "missing":
					method, path = "DELETE", "/api/employees/999"
					mock.ExpectQuery(`SELECT .*employees`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
					mock.ExpectRollback()
					want = 404
				case "insert":
					mock.ExpectQuery(`INSERT INTO "employees"`).WillReturnError(errors.New("private password sql failure"))
					mock.ExpectRollback()
				case "commit":
					mock.ExpectQuery(`INSERT INTO "employees"`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(201))
					mock.ExpectCommit().WillReturnError(errors.New("private commit failure"))
				}
			}
			w := requestAs(b, "administrator", method, path, body)
			if w.Code != want || strings.Contains(w.Body.String(), "private") {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
}
func TestServiceCannotBypassFieldGrants(t *testing.T) {
	b, _ := mockBackend(t)
	a, err := services.NewEmployeeService(b.Client)
	check(t, err)
	p := testPrincipal(t, "administrator")
	if _, err = a.Save(context.Background(), p, 1, services.EmployeeInput{}); err == nil {
		t.Fatal("missing policy allowed mutation")
	}
}

type privateSource struct{ actionSource }

func (privateSource) Describe() (grid.Description, error) {
	return grid.Description{Fields: []grid.Field{{ID: "id", Type: grid.Integer, Primary: true}, {ID: "private_memo", Type: grid.String, Exposure: orm.Private}}}, nil
}
func TestPrivateClassificationCannotBeOverridden(t *testing.T) {
	_, err := grid.New(grid.Config{ID: "employees", Policy: grid.PolicyFunc(func(context.Context, auth.Principal, grid.Access) (bool, error) { return true, nil })}, privateSource{})
	if !errors.Is(err, grid.ErrConfiguration) {
		t.Fatal("private inventory accepted", err)
	}
}
func TestEmployeeUpdateSalaryAndRelationRollback(t *testing.T) {
	t.Run("update salary", func(t *testing.T) {
		b, mock := mockBackend(t)
		mock.ExpectBegin()
		mock.ExpectQuery(`SELECT .*employees.*WHERE`).WithArgs(201).WillReturnRows(sqlmock.NewRows([]string{"id", "first_name", "last_name", "email", "salary", "status", "skills"}).AddRow(201, "Anna", "Bauer", "anna@example.test", "50.00", "active", `[]`))
		mock.ExpectExec(`UPDATE "employees" SET .*salary`).WithArgs("75.00", sqlmock.AnyArg(), 201).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`SELECT .*employees.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id", "first_name", "last_name", "email", "salary", "status", "skills"}).AddRow(201, "Anna", "Bauer", "anna@example.test", "75.00", "active", `[]`))
		mock.ExpectCommit()
		w := requestAs(b, "administrator", "PATCH", "/api/employees/201", `{"salary":"75.00"}`)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
	})
	t.Run("graph failure rolls back parent", func(t *testing.T) {
		b, mock := mockBackend(t)
		mock.ExpectBegin()
		mock.ExpectQuery(`SELECT COUNT.*projects`).WithArgs(1).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
		mock.ExpectQuery(`INSERT INTO "employees"`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(202))
		mock.ExpectExec(`DELETE FROM "employee_projects"`).WillReturnError(errors.New("private relation failure"))
		mock.ExpectRollback()
		w := requestAs(b, "administrator", "POST", "/api/employees", `{"first_name":"New","last_name":"Person","email":"new@example.test","project_ids":[1]}`)
		if w.Code != 500 || strings.Contains(w.Body.String(), "private") {
			t.Fatal(w.Code, w.Body.String())
		}
	})
}

func TestEmployeeDetailRelationsRequireTargetPermissions(t *testing.T) {
	b, mock := mockBackend(t)
	mock.ExpectQuery(`SELECT .*employees.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id", "first_name", "last_name", "email", "status", "skills", "department_id"}).AddRow(1, "Anna", "Bauer", "anna@example.test", "active", `[]`, 1))
	w := requestAs(b, "narrow-reader", "GET", "/api/employees/1", "")
	if w.Code != 200 || strings.Contains(w.Body.String(), `"department":`) || strings.Contains(w.Body.String(), `"projects":`) || strings.Contains(w.Body.String(), "salary") {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, path := range []string{"/api/departments/1", "/api/projects/1"} {
		w = requestAs(b, "narrow-reader", "GET", path, "")
		if w.Code != 403 {
			t.Fatal(path, w.Code)
		}
	}
}

func TestOptionsUsesTrustedRequestPrincipal(t *testing.T) {
	b, mock := mockBackend(t)
	mock.ExpectQuery(`SELECT COUNT.*departments`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT "departments"\."id", "departments"\."name".*LIMIT 11`).WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(1, "Engineering"))
	w := requestAs(b, "manager", "POST", "/api/grids/employees/options/department", `{"pageSize":10}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Engineering") {
		t.Fatal(w.Code, w.Body.String())
	}
	w = requestAs(b, "guest", "POST", "/api/grids/employees/options/department", `{"pageSize":10}`)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}

func TestSalaryWriteDeniedEvenWithEmployeeUpdatePermission(t *testing.T) {
	b, _ := mockBackend(t)
	w := requestAs(b, "public-editor", "PATCH", "/api/employees/1", `{"salary":"100.00"}`)
	if w.Code != 403 {
		t.Fatal("field grant bypassed", w.Code, w.Body.String())
	}
}

func TestPrivateFieldsCannotBeUsedAsQueryOracles(t *testing.T) {
	b, _ := mockBackend(t)
	for _, role := range []string{"employee", "manager", "administrator"} {
		for _, field := range []string{"password", "private_memo", "unknown"} {
			for _, body := range []string{
				`{"sort":[{"field":"` + field + `","direction":"asc"}]}`,
				`{"filters":{"field":"` + field + `","operator":"eq","value":"secret"}}`,
			} {
				w := requestAs(b, role, "POST", "/api/grids/employees/query", body)
				if w.Code != 400 && w.Code != 403 {
					t.Fatal(role, field, w.Code, w.Body.String())
				}
				if strings.Contains(w.Body.String(), field) || strings.Contains(w.Body.String(), "secret") {
					t.Fatal("query error disclosed private input", w.Body.String())
				}
			}
		}
	}
}
