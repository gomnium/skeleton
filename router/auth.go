package router

import (
	"github.com/gomnium/gomnium/auth/session"
	gc "github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/skeleton/controller"
)

func Auth(r *router.Router, c *controller.AuthController) error {
	for _, v := range []struct {
		method, path string
		access       router.AccessPolicy
		fn           gc.Func
	}{
		{"POST", "/api/auth/testing", router.Secure, c.Login},
		{"POST", "/api/auth/login", router.Public, c.Login},
		// Public so invalid/expired sessions can still be destroyed. The handler
		// obtains account authority only from authentication.From; SCS checks Origin.
		{"POST", "/api/auth/logout", router.Public, c.Logout},
		{"GET", "/api/auth/me", router.Secure, c.Current},
		{"PUT", "/api/auth/me/preferences", router.Secure, c.Preferences},
	} {
		h := gc.Action(v.fn, func(o *gc.Options) error {
			o.RejectUnknownFields = true
			o.StrictResponse = true
			o.MaxBodyBytes = 4096
			return nil
		})
		if err := r.Handle(v.method, v.path, session.NoStore(h), router.RouteOptions{Access: v.access}); err != nil {
			return err
		}
	}
	return nil
}
