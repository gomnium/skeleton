package demo

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/router/stdlib"
	"github.com/gomnium/gomnium/server"
)

func TestLocalDemoLoginsRequireLoopbackDevelopment(t *testing.T) {
	t.Setenv("GOMNIUM_SHOW_LOCAL_DEMO_LOGINS", "1")
	t.Setenv("GOMNIUM_DEMO_EMPLOYEE_PASSWORD", "test-employee-password")
	t.Setenv("GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD", "test-administrator-password")

	for _, tc := range []struct {
		name, environment, bind, host, peer string
		want                                int
	}{
		{"local launcher", "development", "127.0.0.1", "127.0.0.1:8080", "127.0.0.1:50000", http.StatusOK},
		{"production", "production", "127.0.0.1", "127.0.0.1:8080", "127.0.0.1:50000", http.StatusNotFound},
		{"network bind", "development", "0.0.0.0", "127.0.0.1:8080", "127.0.0.1:50000", http.StatusNotFound},
		{"foreign host", "development", "127.0.0.1", "example.test:8080", "127.0.0.1:50000", http.StatusNotFound},
		{"remote peer", "development", "127.0.0.1", "127.0.0.1:8080", "192.0.2.1:50000", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cfg server.Config
			cfg.App.Environment, cfg.Server.Host = tc.environment, tc.bind
			r, err := router.New(stdlib.Name, stdlib.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if err := RegisterLocalLogins(r, cfg); err != nil {
				t.Fatal(err)
			}
			h, err := r.Finalize()
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodGet, "/api/local-demo-logins", nil)
			req.Host, req.RemoteAddr = tc.host, tc.peer
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
			if tc.want == http.StatusOK {
				if w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), "test-administrator-password") || !strings.Contains(w.Body.String(), "test-employee-password") {
					t.Fatal("local demo response must include both test accounts and disable caching")
				}
			} else if strings.Contains(w.Body.String(), "test-administrator-password") {
				t.Fatal("administrator credential exposed outside the local launcher")
			}
		})
	}
}
