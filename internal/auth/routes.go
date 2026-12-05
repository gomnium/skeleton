package auth

import (
	"github.com/gomnium/gomnium/auth/session"
	gc "github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/router"
)

func RegisterRoutes(r *router.Router, c *AuthController) error {
	for _, v := range []struct {
		method, path string
		access       router.AccessPolicy
		fn           gc.Func
	}{
		{"POST", "/api/auth/login", router.Public, c.Login},
		// Public so invalid/expired sessions can still be destroyed. The handler
		// obtains account authority only from authentication.From; SCS checks Origin.
		{"POST", "/api/auth/logout", router.Public, c.Logout},
		{"GET", "/api/auth/me", router.Secure, c.Current},
		{"PUT", "/api/auth/me/preferences", router.Secure, c.Preferences},
	} {
		h := gc.Action(v.fn, gc.StrictJSON(4096))
		if err := r.Handle(v.method, v.path, session.NoStore(h), router.RouteOptions{Access: v.access}); err != nil {
			return err
		}
	}
	// Keep the existing method and path so endpoint grants and revocations survive.
	if c.Applications != nil && c.Security.Navigation.DB != nil {
		return r.Handle("GET", "/api/administration/menu", session.NoStore(gc.Action(c.Menu)),
			router.RouteOptions{Access: router.Secure, Name: "management.menu", Description: "Visible navigation"})
	}
	return nil
}
