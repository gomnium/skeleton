package tests

// Only test doubles implement these framework contracts. Production uses the
// persistent framework Auth/RBAC stores and SCS; no header-based identity exists.
import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	authorization "github.com/gomnium/gomnium/auth/middleware/rbac"
	"github.com/gomnium/gomnium/auth/rbac"
	"github.com/gomnium/gomnium/router"
	security "github.com/gomnium/skeleton/internal/auth"
)

type testAccounts struct{}

func (testAccounts) User(_ context.Context, id string) (auth.User, error) {
	return auth.User{ID: id}, nil
}
func (testAccounts) Find(_ context.Context, k auth.Key) (auth.User, error) {
	return auth.User{ID: k.Subject}, nil
}
func (testAccounts) Provision(context.Context, auth.Claims) (auth.User, error) {
	return auth.User{}, auth.ErrProvisioning
}
func (testAccounts) Sync(context.Context, string, auth.Claims, time.Time) error { return nil }
func (testAccounts) Link(context.Context, auth.SessionRecord, auth.Claims, time.Time) error {
	return auth.ErrCredentials
}
func (testAccounts) Unlink(context.Context, auth.SessionRecord, auth.Key) error {
	return auth.ErrCredentials
}
func testRecord(role string) auth.SessionRecord {
	return auth.SessionRecord{UserID: role, Key: auth.Key{Provider: "local", Issuer: "local", Subject: role}, AuthenticatedAt: time.Now().Add(-time.Minute)}
}
func testPrincipal(t *testing.T, role string) auth.Principal {
	t.Helper()
	s, e := auth.NewService(auth.Options{Store: testAccounts{}})
	check(t, e)
	p, e := s.Resume(t.Context(), testRecord(role))
	check(t, e)
	return p
}

type testSessions struct{}

func (testSessions) Read(r *http.Request) (auth.SessionRecord, error) {
	role := r.Header.Get("X-Test-Actor")
	if role == "" {
		role = "employee"
	}
	if role == "guest" {
		return auth.SessionRecord{}, auth.ErrCredentials
	}
	return testRecord(role), nil
}

type testPermissions struct{}

func (testPermissions) Check(_ context.Context, p auth.Principal, match rbac.Match, keys []string) (bool, error) {
	grants := []rbac.Permission{}
	if p.User().ID == "narrow-reader" {
		grants = []rbac.Permission{{Key: "employees:read"}, {Key: "employees.data:read"}}
	}
	if p.User().ID == "public-editor" {
		for _, key := range []string{"employees:read", "employees.data:read", "employees:update", "employees.data:update"} {
			grants = append(grants, rbac.Permission{Key: key})
		}
	}
	roles := []string{}
	if p.User().ID == "employee" || p.User().ID == "manager" || p.User().ID == "administrator" {
		roles = append(roles, "employee")
	}
	if p.User().ID == "manager" {
		roles = append(roles, "manager")
	}
	if p.User().ID == "administrator" {
		roles = append(roles, "manager", "administrator")
	}
	if p.User().ID == "guest" {
		roles = nil
	}
	for _, role := range roles {
		for _, key := range security.Grants(role) {
			grants = append(grants, rbac.Permission{Key: key})
		}
	}
	return rbac.Allows(match, keys, grants), nil
}
func testSecurity(t *testing.T, r *router.Router) (*rbac.Authorizer, *authorization.Adapter) {
	t.Helper()
	svc, e := auth.NewService(auth.Options{Store: testAccounts{}})
	check(t, e)
	adapter, e := authentication.New(svc, testSessions{})
	check(t, e)
	check(t, r.Use(adapter.Middleware))
	check(t, r.SetGuard(adapter))
	a, e := rbac.New(testPermissions{})
	check(t, e)
	az, e := authorization.New(a)
	check(t, e)
	return a, az
}
