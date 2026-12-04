package tests

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	appcontroller "github.com/gomnium/skeleton/controller"
	"github.com/gomnium/skeleton/services"
)

func TestListAndQueryEndpoints(t *testing.T) {
	for _, resource := range []string{"employees", "departments", "projects"} {
		for _, method := range []string{"GET", "POST"} {
			t.Run(resource+method, func(t *testing.T) {
				b, mock := mockBackend(t)
				mock.ExpectQuery(`SELECT COUNT`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
				rows := employeeRows(1, 1)
				if resource == "departments" {
					rows = sqlmock.NewRows([]string{"id", "name", "description", "active"}).AddRow(1, "Engineering", nil, true)
				}
				if resource == "projects" {
					rows = sqlmock.NewRows([]string{"id", "name", "status", "start_date", "budget"}).AddRow(1, "Platform", "active", nil, "10000.01")
				}
				mock.ExpectQuery(`SELECT .*LIMIT`).WillReturnRows(rows)
				path := "/api/" + resource + "/grid/list"
				body := ""
				if method == "POST" {
					path = "/api/" + resource + "/grid/query"
					body = `{}`
				}
				request := httptest.NewRequest(method, path, strings.NewReader(body))
				request.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				b.Handler.ServeHTTP(w, request)
				if w.Code != 200 || !strings.Contains(w.Body.String(), `"totalRows":1`) || strings.Contains(w.Body.String(), "salary") {
					t.Fatal(w.Code, w.Body.String())
				}
			})
		}
	}
}

func TestDetailEndpointsAndRelations(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	t.Run("employee", func(t *testing.T) {
		b, mock := mockBackend(t)
		mock.ExpectQuery(`SELECT .*employees.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id", "first_name", "last_name", "email", "birth_date", "status", "skills", "created_at", "updated_at", "department_id"}).AddRow(1, "Anna", "Bauer", "anna@example.test", time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC), "active", `["go"]`, now, now, 1))
		mock.ExpectQuery(`SELECT .*departments.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(1, "Engineering"))
		mock.ExpectQuery(`SELECT COUNT.*projects.*employee_projects`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
		mock.ExpectQuery(`SELECT .*projects.*employee_projects.*LIMIT 100`).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "status"}).AddRow(1, "Platform", "active").AddRow(2, "Portal", "planned"))
		w := httptest.NewRecorder()
		b.Handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/employees/grid/record/id/1", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"birth_date":"1990-01-02"`) || !strings.Contains(w.Body.String(), `"total":2`) || strings.Contains(w.Body.String(), "salary") {
			t.Fatal(w.Code, w.Body.String())
		}
	})
	t.Run("department", func(t *testing.T) {
		b, mock := mockBackend(t)
		mock.ExpectQuery(`SELECT .*departments.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "active"}).AddRow(1, "Engineering", nil, true))
		mock.ExpectQuery(`SELECT COUNT.*employees.*department_id`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
		mock.ExpectQuery(`SELECT .*employees.*department_id.*LIMIT 100`).WillReturnRows(sqlmock.NewRows([]string{"id", "first_name", "last_name", "status"}).AddRow(1, "Anna", "Bauer", "active"))
		w := httptest.NewRecorder()
		b.Handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/departments/grid/record/id/1", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"employees":{"hasMore":false`) || strings.Contains(w.Body.String(), "salary") {
			t.Fatal(w.Code, w.Body.String())
		}
	})
	t.Run("project", func(t *testing.T) {
		b, mock := mockBackend(t)
		mock.ExpectQuery(`SELECT .*projects.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "status", "start_date", "budget", "created_at"}).AddRow(1, "Platform", nil, "active", nil, "90071992547.99", now))
		mock.ExpectQuery(`SELECT COUNT.*employees.*employee_projects`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
		mock.ExpectQuery(`SELECT .*employees.*employee_projects.*LIMIT 100`).WillReturnRows(sqlmock.NewRows([]string{"id", "first_name", "last_name", "status"}).AddRow(1, "Anna", "Bauer", "active"))
		w := httptest.NewRecorder()
		b.Handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/projects/grid/record/id/1", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"budget":"90071992547.99"`) || strings.Contains(w.Body.String(), "salary") {
			t.Fatal(w.Code, w.Body.String())
		}
	})
}

func TestControllerJSONValidationAndServiceDependencies(t *testing.T) {
	b, _ := mockBackend(t)
	for _, tc := range []struct {
		body, media string
		status      int
	}{
		{`{`, "application/json", 400}, {`null`, "application/json", 400}, {`{} {}`, "application/json", 400}, {`{}`, "text/plain", 415},
	} {
		request := httptest.NewRequest("POST", "/api/employees/grid/query", strings.NewReader(tc.body))
		request.Header.Set("Content-Type", tc.media)
		w := httptest.NewRecorder()
		b.Handler.ServeHTTP(w, request)
		if w.Code != tc.status {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	for _, fn := range []func() error{
		func() error { _, err := services.NewEmployeeService(nil); return err }, func() error { _, err := services.NewDepartmentService(nil); return err }, func() error { _, err := services.NewProjectService(nil); return err },
		func() error { _, err := appcontroller.NewEmployeeController(nil); return err }, func() error { _, err := appcontroller.NewDepartmentController(nil); return err }, func() error { _, err := appcontroller.NewProjectController(nil); return err },
	} {
		if err := fn(); err == nil {
			t.Fatal("missing dependency accepted")
		}
	}
	// All errors retain the Controller Problem contract.
	w := httptest.NewRecorder()
	b.Handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/projects/grid/record/id/invalid", nil))
	var problem map[string]any
	check(t, json.Unmarshal(w.Body.Bytes(), &problem))
	if problem["code"] != "invalid_id" {
		t.Fatal(problem)
	}
}
