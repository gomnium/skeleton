package demo

import (
	"encoding/json"
	"net"
	"net/http"
	"os"

	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/server"
)

type localDemoLogin struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func RegisterLocalLogins(r *router.Router, cfg server.Config) error {
	if cfg.App.Environment != "development" || cfg.Server.Host != "127.0.0.1" ||
		os.Getenv("GOMNIUM_SHOW_LOCAL_DEMO_LOGINS") != "1" {
		return nil
	}
	employee := os.Getenv("GOMNIUM_DEMO_EMPLOYEE_PASSWORD")
	admin := os.Getenv("GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD")
	if employee == "" || admin == "" {
		return nil
	}
	logins := []localDemoLogin{{Login: "employee", Password: employee}, {Login: "administrator", Password: admin}}
	return r.GET("/api/local-demo-logins", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		host, _, hostErr := net.SplitHostPort(req.Host)
		peer, _, peerErr := net.SplitHostPort(req.RemoteAddr)
		if hostErr != nil || host != "127.0.0.1" || peerErr != nil || !net.ParseIP(peer).IsLoopback() {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(logins)
	}), router.RouteOptions{Access: router.Public})
}
