package tests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/router/stdlib"
	"github.com/gomnium/skeleton/models"
	"github.com/gomnium/skeleton/modules/directory"
)

// This fixture has a real Secure route and finalized binding. The guard always
// denies execution; a test-scoped policy permits only metadata/callback evaluation.
func TestEditAvailabilityRequiresBindingAndIndependentRouteProtection(t *testing.T) {
	r, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	check(t, r.SetGuard(router.GuardFunc(func(*http.Request, router.Route) (router.Identity, error) {
		return router.Identity{}, router.ErrForbidden
	})))
	d, err := controller.NewDescriptor(controller.Metadata{ID: "employees", Title: "Employees", SourceLanguage: "en", Actions: []controller.ActionMetadata{{ID: "edit", Label: "Edit", RouteNames: []string{"employees.edit"}}}})
	check(t, err)
	bindings, err := controller.NewBindings(r, d)
	check(t, err)
	bound, err := bindings.Bind("employees", "edit", func(c *controller.Context) error { t.Error("protected action executed"); return c.NoContent(204) })
	check(t, err)
	group, err := r.SecureGroup("/api")
	check(t, err)
	check(t, bound.Handle(group, "PATCH", "/employees/{id}", router.RouteOptions{Name: "employees.edit"}))
	for _, enabled := range []bool{false, true} {
		_, err = grid.New(grid.Config{ID: "employees", Identity: &grid.Identity{}, Policy: grid.PublicPolicy{Fields: []string{"id", "status"}}, Actions: []grid.Action{{ID: "edit", Placement: grid.RowPlacement, Enabled: enabled, Binding: bound, Route: "employees.edit"}}}, actionSource{})
		if !errors.Is(err, grid.ErrConfiguration) {
			t.Fatalf("unfinalized binding accepted (enabled=%t): %v", enabled, err)
		}
	}
	h, err := bindings.Finalize()
	check(t, err)
	calls := 0
	policy := grid.PolicyFunc(func(_ context.Context, _ auth.Principal, a grid.Access) (bool, error) {
		return a.Operation == grid.Read || a.Operation == grid.ActionPermission && a.Action == "edit", nil
	})
	fixture := actionSource{}
	g, err := grid.New(grid.Config{ID: "employees", Identity: &grid.Identity{}, Policy: policy, Actions: []grid.Action{{ID: "edit", Placement: grid.RowPlacement, Enabled: true, Binding: bound, Route: "employees.edit", Fields: []string{"status"}, CanExecute: func(ctx context.Context, p auth.Principal, id string, row grid.Row) (grid.Availability, error) {
		calls++
		return directory.EmployeeEditAvailability(ctx, p, id, row)
	}}}}, fixture)
	check(t, err)
	page, err := g.Query(t.Context(), auth.Principal{}, grid.Request{})
	check(t, err)
	if calls != 2 || !page.Rows[0].Actions["edit"].Enabled || page.Rows[1].Actions["edit"].Enabled {
		t.Fatal(page.Rows, calls)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("PATCH", "/api/employees/1", nil))
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	t.Run("nonexecutable disabled descriptors", func(t *testing.T) {
		cfg := grid.Config{ID: "employees", Identity: &grid.Identity{}, Policy: grid.PolicyFunc(func(_ context.Context, _ auth.Principal, a grid.Access) (bool, error) {
			return a.Operation == grid.Read || a.Operation == grid.ActionPermission && (a.Action == "create" || a.Action == "edit" || a.Action == "delete"), nil
		}), Actions: []grid.Action{
			{ID: "create", Placement: grid.Toolbar, Enabled: false},
			{ID: "edit", Placement: grid.RowPlacement, Enabled: false},
			{ID: "delete", Placement: grid.RowPlacement, Enabled: false},
		}}
		disabled, err := grid.New(cfg, fixture)
		check(t, err)
		schema, err := disabled.Schema(t.Context(), auth.Principal{})
		check(t, err)
		if len(schema.Actions) != 3 {
			t.Fatalf("disabled descriptors missing: %+v", schema.Actions)
		}
		for _, a := range schema.Actions {
			if a.Enabled || a.Route != "" {
				t.Fatalf("disabled descriptor advertises execution: %+v", a)
			}
			wire, err := json.Marshal(a)
			check(t, err)
			if strings.Contains(string(wire), `"route"`) || !strings.Contains(string(wire), `"enabled":false`) {
				t.Fatalf("unsafe disabled descriptor JSON: %s", wire)
			}
		}
		page, err := disabled.Query(t.Context(), auth.Principal{}, grid.Request{})
		check(t, err)
		if len(page.Rows) != 2 {
			t.Fatal(page.Rows)
		}
		for _, row := range page.Rows {
			for _, id := range []string{"edit", "delete"} {
				if a, ok := row.Actions[id]; !ok || a.Enabled {
					t.Fatalf("disabled row action %s: %+v", id, row)
				}
			}
		}
		// Disabled presentation is still subject to current action permission.
		cfg.Policy = grid.PublicPolicy{Fields: []string{"id", "status"}}
		denied, err := grid.New(cfg, fixture)
		check(t, err)
		schema, err = denied.Schema(t.Context(), auth.Principal{})
		check(t, err)
		if len(schema.Actions) != 0 {
			t.Fatalf("denied descriptors disclosed: %+v", schema.Actions)
		}
		// Descriptors create no endpoints; an existing Secure binding stays guarded.
		for _, tc := range []struct {
			method, path string
			status       int
		}{
			{"POST", "/api/employees", http.StatusNotFound},
			{"DELETE", "/api/employees/1", http.StatusMethodNotAllowed},
			{"PATCH", "/api/employees/1", http.StatusForbidden},
		} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("%s %s: got %d, want %d", tc.method, tc.path, w.Code, tc.status)
			}
		}
	})
	t.Run("execution configuration requires valid binding", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			change func(*grid.Action)
		}{
			{"enabled", func(a *grid.Action) { a.Enabled = true }},
			{"route", func(a *grid.Action) { a.Route = "employees.edit" }},
			{"controller", func(a *grid.Action) { a.ControllerID = "employees" }},
			{"alias", func(a *grid.Action) { a.AliasFor = "edit" }},
			{"export", func(a *grid.Action) { a.Export = true }},
			{"fields", func(a *grid.Action) { a.Fields = []string{"status"} }},
			{"row callback", func(a *grid.Action) { a.CanExecute = directory.EmployeeEditAvailability }},
			{"batch callback", func(a *grid.Action) {
				a.EvaluateBatch = func(context.Context, auth.Principal, string, []grid.Row) ([]grid.Availability, error) {
					t.Error("invalid batch callback executed")
					return nil, nil
				}
			}},
			{"request callback", func(a *grid.Action) {
				a.ID = "create"
				a.Placement = grid.Toolbar
				a.Available = func(context.Context, auth.Principal, string) (grid.Availability, error) {
					t.Error("invalid request callback executed")
					return grid.Availability{Enabled: true}, nil
				}
			}},
			{"uninitialized binding", func(a *grid.Action) { a.Binding = &controller.BoundAction{} }},
			{"missing route", func(a *grid.Action) { a.Binding = bound; a.Route = "employees.missing" }},
			{"wrong action identity", func(a *grid.Action) { a.Binding = bound; a.Route = "employees.edit"; a.ID = "delete" }},
			{"wrong controller identity", func(a *grid.Action) { a.Binding = bound; a.Route = "employees.edit"; a.ControllerID = "other" }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				for _, enabled := range []bool{false, true} {
					a := grid.Action{ID: "edit", Placement: grid.RowPlacement, Enabled: enabled}
					tc.change(&a)
					_, err := grid.New(grid.Config{ID: "employees", Identity: &grid.Identity{}, Policy: policy, Actions: []grid.Action{a}}, fixture)
					if !errors.Is(err, grid.ErrConfiguration) {
						t.Fatalf("invalid execution configuration accepted (enabled=%t): %v", a.Enabled, err)
					}
				}
			})
		}
	})
	disabled, err := grid.New(grid.Config{ID: "employees", Identity: &grid.Identity{}, Policy: policy, Actions: []grid.Action{{ID: "edit", Placement: grid.RowPlacement, Enabled: false, Binding: bound, Route: "employees.edit", Fields: []string{"status"}, CanExecute: func(context.Context, auth.Principal, string, grid.Row) (grid.Availability, error) {
		t.Error("disabled callback executed")
		return grid.Availability{}, nil
	}}}}, fixture)
	check(t, err)
	_, err = disabled.Query(t.Context(), auth.Principal{}, grid.Request{})
	check(t, err)
	// Protected inventory exists, but anonymous policies cannot grant access.
	b, _ := mockBackend(t)
	source, err := grid.Orm[models.Employee](b.Client)
	check(t, err)
	g2, err := grid.New(grid.Config{ID: "employees", Policy: grid.PolicyFunc(func(context.Context, auth.Principal, grid.Access) (bool, error) { return true, nil })}, source)
	check(t, err)
	if err = g2.AuthorizeField(t.Context(), auth.Principal{}, "salary", grid.Read); !errors.Is(err, grid.ErrDenied) {
		t.Fatal(err)
	}

}

type actionSource struct{}

func (actionSource) Describe() (grid.Description, error) {
	return grid.Description{Fields: []grid.Field{{ID: "id", Type: grid.Integer, Primary: true, Unique: true}, {ID: "status", Type: grid.String}}}, nil
}
func (actionSource) Fetch(context.Context, auth.Principal, grid.Criteria) ([]grid.Row, error) {
	return []grid.Row{{"id": 1, "status": "active"}, {"id": 2, "status": "archived"}}, nil
}

func TestSPAFallbackPreservesSecureGuard(t *testing.T) {
	r, err := router.New("stdlib", stdlib.Options{})
	check(t, err)
	root, err := os.OpenRoot("../frontend/public")
	check(t, err)
	defer root.Close()
	index, err := root.ReadFile("index.html")
	check(t, err)
	// F1 now mounts only GET/HEAD /, without a redirect or catch-all route.
	check(t, r.AddPublicFile("/", root, "index.html"))
	if err := r.AddPublicFile("/invalid/", root, "index.html"); !errors.Is(err, router.ErrInvalidRoute) {
		t.Fatalf("non-root trailing slash accepted: %v", err)
	}
	check(t, r.AddPublicDir("/assets", root))
	check(t, r.SetSPAFallback(router.SPAOptions{FS: root.FS(), Index: "index.html", ExcludePrefixes: []string{"/private"}}))
	guardCalls, handlerCalls := 0, 0
	check(t, r.SetGuard(router.GuardFunc(func(q *http.Request, route router.Route) (router.Identity, error) {
		guardCalls++
		if route.Access != router.Secure || route.Name != "private.report" {
			t.Errorf("guard received incorrect route: %+v", route)
		}
		switch q.Header.Get("Authorization") {
		case "forbidden":
			return router.Identity{}, router.ErrForbidden
		case "empty":
			return router.Identity{}, nil
		case "valid":
			return router.Identity{Subject: "fixture"}, nil
		default:
			return router.Identity{}, router.ErrUnauthenticated
		}
	})))
	check(t, r.AddSecureRoute("GET", "/private/report", http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		handlerCalls++
		if id, ok := router.IdentityFrom(q); !ok || id.Subject != "fixture" || q.Header.Get("Authorization") != "valid" {
			t.Error("protected handler executed without validated identity")
		}
		http.Error(w, "protected report missing", http.StatusNotFound)
	}), router.RouteOptions{Name: "private.report"}))
	h, err := r.Finalize()
	check(t, err)
	for _, manual := range []bool{false, true} {
		name := "httptest"
		if manual {
			name = "constructed request"
		}
		t.Run(name, func(t *testing.T) {
			request := func(method, path string) *http.Request {
				if manual {
					// Bypass NewRequest's method/URL normalization and forge stale
					// routing hints. The compiled table must still select the guard.
					q := &http.Request{Method: method, URL: &url.URL{Path: path}, Header: http.Header{"Accept": {"text/html"}}, RequestURI: "/dashboard", Pattern: "GET /dashboard"}
					q.SetPathValue("id", "forged")
					return q
				}
				q := httptest.NewRequest(method, path, nil)
				q.Header.Set("Accept", "text/html")
				return q
			}
			for _, method := range []string{"GET", "HEAD"} {
				for _, tc := range []struct {
					credential string
					status     int
				}{
					{"", http.StatusUnauthorized}, {"forbidden", http.StatusForbidden}, {"empty", http.StatusInternalServerError},
				} {
					q := request(method, "/private/report")
					q.Header.Set("Authorization", tc.credential)
					beforeGuard, beforeHandler := guardCalls, handlerCalls
					w := httptest.NewRecorder()
					h.ServeHTTP(w, q)
					if w.Code != tc.status || guardCalls != beforeGuard+1 || handlerCalls != beforeHandler || strings.Contains(w.Body.String(), string(index)) {
						t.Fatalf("%s credential=%q: status=%d guard=%d handler=%d body=%q", method, tc.credential, w.Code, guardCalls-beforeGuard, handlerCalls-beforeHandler, w.Body.String())
					}
				}
			}
			for _, method := range []string{"POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE", "get", ""} {
				q := request(method, "/private/report")
				// NewRequest treats an empty method as GET; test a literal empty
				// method too, as direct handler callers can supply one.
				q.Method = method
				beforeGuard, beforeHandler := guardCalls, handlerCalls
				w := httptest.NewRecorder()
				h.ServeHTTP(w, q)
				if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "GET, HEAD" || guardCalls != beforeGuard || handlerCalls != beforeHandler || strings.Contains(w.Body.String(), string(index)) {
					t.Fatalf("method %q: status=%d Allow=%q body=%q", method, w.Code, w.Header().Get("Allow"), w.Body.String())
				}
			}
			// An authorized matched 404 remains an application response.
			q := request("GET", "/private/report")
			q.Header.Set("Authorization", "valid")
			beforeGuard, beforeHandler := guardCalls, handlerCalls
			w := httptest.NewRecorder()
			h.ServeHTTP(w, q)
			if w.Code != http.StatusNotFound || w.Body.String() != "protected report missing\n" || guardCalls != beforeGuard+1 || handlerCalls != beforeHandler+1 {
				t.Fatalf("matched 404 replaced: %d %q", w.Code, w.Body.String())
			}
			for _, tc := range []struct {
				method, path string
				status       int
				shell        bool
			}{
				{"GET", "/", 200, true}, {"HEAD", "/", 200, false}, {"POST", "/", 405, false},
				{"GET", "/dashboard", 200, true}, {"HEAD", "/dashboard", 200, false}, {"POST", "/dashboard", 404, false},
				{"GET", "/api/missing", 404, false}, {"GET", "/private/missing", 404, false},
				{"GET", "/assets/missing", 404, false}, {"GET", "/missing.js", 404, false},
			} {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, request(tc.method, tc.path))
				if w.Code != tc.status || w.Header().Get("Location") != "" {
					t.Fatalf("%s %s: status=%d Location=%q", tc.method, tc.path, w.Code, w.Header().Get("Location"))
				}
				if tc.shell && w.Body.String() != string(index) || !tc.shell && strings.Contains(w.Body.String(), string(index)) || tc.method == "HEAD" && w.Body.Len() != 0 {
					t.Fatalf("%s %s: unexpected body %q", tc.method, tc.path, w.Body.String())
				}
			}
			// Native canonical redirects must lead back through the guard.
			w = httptest.NewRecorder()
			h.ServeHTTP(w, request("GET", "/private//report"))
			if w.Code != http.StatusTemporaryRedirect || w.Header().Get("Location") != "/private/report" {
				t.Fatalf("canonical redirect: %d %q", w.Code, w.Header().Get("Location"))
			}
			q = request("GET", w.Header().Get("Location"))
			w = httptest.NewRecorder()
			h.ServeHTTP(w, q)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("redirect bypassed guard: %d %q", w.Code, w.Body.String())
			}
		})
	}
}
