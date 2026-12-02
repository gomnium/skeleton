package tests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gomnium/gomnium/grid"
)

func employeeRows(start, count int) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"id", "first_name", "last_name", "email", "birth_date", "status", "skills", "department_id"})
	for i := start; i < start+count; i++ {
		rows.AddRow(i, "Anna", "Bauer", fmt.Sprintf("e%d@example.test", i), time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC), "active", `["go","sql"]`, 1)
	}
	return rows
}

func TestGridMetadataAndSecurity(t *testing.T) {
	b, _ := mockBackend(t)
	schema, err := b.Employees.Schema(t.Context(), testPrincipal(t, "employee"))
	check(t, err)
	if schema.Grid.PageSize != 10 || !slices.Equal(schema.Grid.AllowedPageSizes, []int{10, 25, 50, 100}) || !schema.RowKey {
		t.Fatal(schema)
	}
	types := map[string]grid.Type{"id": grid.Integer, "first_name": grid.String, "birth_date": grid.Date, "status": grid.Enum, "skills": grid.Set, "department": grid.Relation, "projects": grid.Relation, "created_at": grid.DateTime}
	for _, f := range schema.Fields {
		if f.ID == "salary" || f.ID == "password" {
			t.Fatal("private metadata exposed")
		}
		if typ, ok := types[f.ID]; ok && f.Type != typ {
			t.Fatal(f)
		}
		delete(types, f.ID)
		if f.ID == "skills" && (f.Sortable || len(f.Values) != 5 || !slices.Contains(f.FilterOperators, grid.ContainsAll)) {
			t.Fatal(f)
		}
		if f.ID == "birth_date" && !f.Nullable {
			t.Fatal(f)
		}
		if f.ID == "department" && (f.Relation.Kind != "belongsTo" || f.Relation.OptionsRoute != "employees.department_options") {
			t.Fatal(f)
		}
	}
	if len(types) > 0 {
		t.Fatal("missing metadata", types)
	}
	if !slices.Equal(schema.DefaultSort, []grid.Sort{{Field: "last_name", Direction: grid.Asc}, {Field: "first_name", Direction: grid.Asc}}) {
		t.Fatal(schema.DefaultSort)
	}
	if len(schema.Actions) != 1 || schema.Actions[0].ID != "details" || !schema.Actions[0].Enabled {
		t.Fatal(schema.Actions)
	}
	if slices.Contains(schema.Columns, "id") {
		t.Fatal("identity must be independent of visible id")
	}
	writeExample(t, "employees-schema.json", schema)
}

func TestGridPaginationExecutesBoundedSQL(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		page, total, returned int
		next, previous        bool
	}{
		{"default", 0, 100, 11, true, false}, {"middle", 2, 100, 11, true, true}, {"last", 10, 100, 10, false, true},
		{"empty", 1, 0, 0, false, false}, {"out_of_range", 11, 100, 0, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, mock := mockBackend(t)
			page := tc.page
			if page == 0 {
				page = 1
			}
			mock.ExpectQuery(`SELECT COUNT`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(tc.total))
			sql := `SELECT .*ORDER BY .*last_name.*first_name.*id.*LIMIT 11`
			if page > 1 {
				sql += fmt.Sprintf(` OFFSET %d`, (page-1)*10)
			}
			mock.ExpectQuery(sql).WillReturnRows(employeeRows((page-1)*10+1, tc.returned))
			out, err := b.Employees.Query(t.Context(), testPrincipal(t, "employee"), grid.Request{Page: tc.page})
			check(t, err)
			n := min(tc.returned, 10)
			if len(out.Rows) != n || out.Pagination.Page != page || *out.Pagination.TotalRows != tc.total || *out.Pagination.TotalPages != (tc.total+9)/10 || out.Pagination.HasNext != tc.next || out.Pagination.HasPrevious != tc.previous {
				t.Fatal(out.Pagination, len(out.Rows))
			}
			keys := map[string]bool{}
			for _, row := range out.Rows {
				if row.Key == "" || keys[row.Key] || row.Values["id"] != nil || row.Values["salary"] != nil || !row.Actions["details"].Enabled {
					t.Fatal(row)
				}
				keys[row.Key] = true
			}
			if tc.name == "default" {
				writeExample(t, "employees-page.json", out)
			}
		})
	}
}

func TestGridFiltersAndSortCompileIntoSQL(t *testing.T) {
	b, mock := mockBackend(t)
	var req grid.Request
	check(t, json.Unmarshal([]byte(`{"pageSize":10,"sort":[{"field":"last_name","direction":"desc"},{"field":"first_name","direction":"asc"}],"filters":{"and":[{"field":"birth_date","operator":"between","value":["1980-01-01","2000-01-01"]},{"field":"skills","operator":"containsAll","value":["go","sql"]},{"or":[{"field":"last_name","operator":"contains","value":"Bau"},{"field":"status","operator":"eq","value":"active"}]}]}}`), &req))
	mock.ExpectQuery(`SELECT COUNT.*birth_date.*>=.*birth_date.*<=.*skills.*@>.*last_name.*LIKE.*OR.*status.*=`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT .*WHERE .*ORDER BY .*last_name.*DESC.*first_name.*id.*LIMIT 11`).WillReturnRows(employeeRows(1, 1))
	page, err := b.Employees.Query(t.Context(), testPrincipal(t, "employee"), req)
	check(t, err)
	raw, err := json.Marshal(page)
	check(t, err)
	if len(page.Rows) != 1 || !strings.Contains(string(raw), `"birth_date":"1990-01-02"`) || !strings.Contains(string(raw), `"skills":["go","sql"]`) {
		t.Fatal(string(raw))
	}
	// Exact decimal filtering/sorting uses the non-sensitive project budget.
	check(t, json.Unmarshal([]byte(`{"sort":[{"field":"budget","direction":"desc"}],"filters":{"field":"budget","operator":"gte","value":"10000.01"}}`), &req))
	mock.ExpectQuery(`SELECT COUNT.*budget.*>=`).WithArgs("10000.01").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT .*ORDER BY .*budget.*DESC.*id.*LIMIT 11`).WithArgs("10000.01").WillReturnRows(sqlmock.NewRows([]string{"id", "name", "status", "start_date", "budget"}).AddRow(1, "Platform", "active", nil, "90071992547.99"))
	page, err = b.Projects.Query(t.Context(), testPrincipal(t, "employee"), req)
	check(t, err)
	raw, err = json.Marshal(page)
	check(t, err)
	if !strings.Contains(string(raw), `"budget":"90071992547.99"`) {
		t.Fatal(string(raw))
	}
}

func TestGridRejectsInvalidQueriesWithoutDatabaseIO(t *testing.T) {
	b, _ := mockBackend(t)
	for _, raw := range []string{
		`{"page":-1}`, `{"pageSize":11}`, `{"pageSize":1001}`,
		`{"sort":[{"field":"id","direction":"asc"}]}`, `{"sort":[{"field":"skills","direction":"asc"}]}`,
		`{"sort":[{"field":"salary","direction":"desc"}]}`, `{"sort":[{"field":"last_name","direction":"sql"}]}`,
		`{"filters":{"field":"unknown","operator":"eq","value":"x"}}`,
		`{"filters":{"field":"status","operator":"contains","value":"act"}}`,
		`{"filters":{"field":"status","operator":"eq","value":"deleted"}}`,
		`{"filters":{"field":"birth_date","operator":"eq","value":"2026-11-01T00:00:00Z"}}`,
		`{"filters":{"field":"skills","operator":"containsAny","value":["private"]}}`,
		`{"filters":{"field":"salary","operator":"gte","value":"1.00"}}`,
	} {
		var req grid.Request
		check(t, json.Unmarshal([]byte(raw), &req))
		_, err := b.Employees.Query(t.Context(), testPrincipal(t, "employee"), req)
		if err == nil {
			t.Fatal("accepted", raw)
		}
	}
	leaf := grid.Expression{Field: "status", Operator: grid.Eq, Value: json.RawMessage(`"active"`)}
	wide := grid.Expression{And: make([]grid.Expression, 65)}
	for i := range wide.And {
		wide.And[i] = leaf
	}
	deep := leaf
	for range 6 {
		deep = grid.Expression{And: []grid.Expression{deep}}
	}
	for _, filter := range []*grid.Expression{&wide, &deep} {
		if _, err := b.Employees.Query(t.Context(), testPrincipal(t, "employee"), grid.Request{Filters: filter}); err == nil {
			t.Fatal("unbounded filter accepted")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := b.Employees.Query(ctx, testPrincipal(t, "employee"), grid.Request{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestBoundedRelationshipOptionsProjection(t *testing.T) {
	b, mock := mockBackend(t)
	mock.ExpectQuery(`SELECT COUNT.*departments.*name.*LIKE`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT "departments"\."id", "departments"\."name" FROM .*LIMIT 11`).WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(1, "Engineering"))
	page, err := b.Employees.Options(t.Context(), testPrincipal(t, "employee"), "department", grid.OptionsRequest{PageSize: 10, Search: "Eng"})
	check(t, err)
	if len(page.Options) != 1 || page.Options[0].Label != "Engineering" {
		t.Fatal(page)
	}
	if _, err = b.Employees.Options(t.Context(), testPrincipal(t, "employee"), "salary", grid.OptionsRequest{}); !errors.Is(err, grid.ErrDenied) {
		t.Fatal(err)
	}
	mock.ExpectQuery(`SELECT COUNT.*projects.*name.*LIKE`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT "projects"\."id", "projects"\."name" FROM .*LIMIT 11`).WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(1, "Platform"))
	page, err = b.Employees.Options(t.Context(), testPrincipal(t, "employee"), "projects", grid.OptionsRequest{PageSize: 10, Search: "Plat"})
	check(t, err)
	if len(page.Options) != 1 || page.Options[0].Label != "Platform" {
		t.Fatal(page)
	}
}

func TestHTTPErrorDoesNotExposeDatabaseCause(t *testing.T) {
	b, mock := mockBackend(t)
	mock.ExpectQuery(`SELECT .*employees.*WHERE`).WillReturnError(errors.New("password=private sql error"))
	w := httptest.NewRecorder()
	b.Handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/employees/1", nil))
	if w.Code != 500 || strings.Contains(w.Body.String(), "private") {
		t.Fatal(w.Code, w.Body.String())
	}
	mock.ExpectQuery(`SELECT .*employees.*WHERE`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	w = httptest.NewRecorder()
	b.Handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/employees/999999", nil))
	if w.Code != 404 {
		t.Fatal(w.Code, w.Body.String())
	}
}

// Example artifacts contain actual framework DTOs backed by mocked SQL rows;
// they are contract examples, never evidence of PostgreSQL execution.
func writeExample(t *testing.T, name string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	check(t, err)
	data = append(data, '\n')
	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_API_EXAMPLES") == "1" {
		check(t, os.MkdirAll("testdata", 0755))
		check(t, os.WriteFile(path, data, 0644))
	}
	want, err := os.ReadFile(path)
	check(t, err)
	if string(want) != string(data) {
		t.Fatalf("%s differs; review and run UPDATE_API_EXAMPLES=1 go test ./tests", name)
	}
}

func TestConfiguredPageSizeReachesEveryGrid(t *testing.T) {
	t.Setenv("GOMNIUM_GRID__PAGE_SIZE", "15")
	b, _ := mockBackend(t)
	for _, resource := range []*grid.Grid{b.Employees, b.Departments, b.Projects} {
		schema, err := resource.Schema(t.Context(), testPrincipal(t, "employee"))
		check(t, err)
		if schema.Grid.PageSize != 15 || !slices.Contains(schema.Grid.AllowedPageSizes, 15) {
			t.Fatalf("unexpected pagination for %s: %+v", schema.Grid.ID, schema.Grid)
		}
	}
}
