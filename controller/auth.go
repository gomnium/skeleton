package controller

import (
	"encoding/json"
	"errors"
	"github.com/gomnium/gomnium/application/profile"
	"github.com/gomnium/gomnium/locale/filesystem"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/apikey"
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	"github.com/gomnium/gomnium/auth/rbac"
	gc "github.com/gomnium/gomnium/controller"
	"github.com/gomnium/skeleton/security"
)

type AuthController struct {
	PublicDirectory string
	Security        *security.Runtime
	Applications    *application.Registry
}

type loginInput struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

func (c *AuthController) Login(ctx *gc.Context) error {
	var in loginInput
	if err := ctx.DecodeJSON(&in); err != nil {
		return err
	}
	p, err := c.Security.Service.Authenticate(ctx.Request.Context(), c.Security.Local, auth.Credentials{Identifier: in.Identifier, Password: in.Password})
	in.Password = ""
	if err != nil {
		if errors.Is(err, auth.ErrUnavailable) {
			return &gc.HTTPError{Status: 503, Code: "auth_unavailable"}
		}
		return &gc.HTTPError{Status: 401, Code: "invalid_credentials"}
	}
	if err = c.Security.Browser.Establish(ctx.Request.Context(), p); err != nil {
		return &gc.HTTPError{Status: 503, Code: "session_unavailable"}
	}
	return ctx.NoContent(204)
}
func (c *AuthController) Logout(ctx *gc.Context) error {
	p, ok := authentication.From(ctx.Request)
	// Account-wide receipt revocation prevents an in-flight request from
	// resurrecting a usable SCS token. Always attempt local cleanup as well.
	var revokeErr error
	if ok {
		revokeErr = c.Security.Accounts.RevokeSessions(ctx.Request.Context(), p.User().ID)
	}
	logoutErr := c.Security.Browser.Logout(ctx.Request.Context())
	if revokeErr != nil || logoutErr != nil {
		return &gc.HTTPError{Status: 503, Code: "logout_unavailable"}
	}
	if !ok {
		// An expired/invalid principal cannot authorize account-wide revocation.
		// Local state is cleared, but do not claim the full logout succeeded.
		return &gc.HTTPError{Status: 401, Code: "unauthenticated"}
	}
	return ctx.NoContent(204)
}
func (c *AuthController) Current(ctx *gc.Context) error {
	p, ok := authentication.From(ctx.Request)
	if !ok {
		return &gc.HTTPError{Status: 401, Code: "unauthenticated"}
	}
	keys := security.PermissionKeys()
	var routes map[string][]application.Page
	browser := p.Session().Key.Provider != apikey.Provider
	if c.Applications != nil && browser {
		if c.Security.Navigation.DB != nil {
			var err error
			routes, err = c.Security.Navigation.Pages(ctx.Request.Context(), c.Applications.Pages())
			if err != nil {
				return detailError(err)
			}
			for _, pages := range routes {
				for _, page := range pages {
					keys = append(keys, page.Grant)
				}
			}
		}
		keys = append(keys, c.Applications.Permissions()...)
		slices.Sort(keys)
		keys = slices.Compact(keys)
	}
	checks := make([]rbac.Check, len(keys))
	for i, key := range keys {
		checks[i] = rbac.Check{Match: rbac.All, Keys: []string{key}}
	}
	decisions, err := c.Security.Authorizer.CheckMany(ctx.Request.Context(), p, checks)
	if err != nil {
		return detailError(err)
	}
	granted := []string{}
	for i, key := range keys {
		if decisions[i] {
			granted = append(granted, key)
		}
	}

	response := map[string]any{"version": "1", "user": map[string]string{"id": p.User().ID}, "permissions": granted}
	if c.Security.Preferences != nil {
		prefs, err := c.Security.Preferences.Read(ctx.Request.Context(), p)
		if err != nil {
			return detailError(err)
		}
		response["preferences"] = prefs
	}
	if c.Applications != nil {
		if !browser {
			response["pages"] = map[string][]application.Page{}
			response["applications"] = []application.Entry{}
			return ctx.JSON(200, response)
		}
		if routes == nil {
			routes = c.Applications.VisiblePages(granted)
		} else {
			for app, pages := range routes {
				routes[app] = slices.DeleteFunc(pages, func(page application.Page) bool {
					return !slices.Contains(granted, page.Grant) || (app != application.StandalonePages && !slices.Contains(granted, page.Permission))
				})
			}
		}
		response["pages"] = routes
		response["applications"] = c.Applications.Visible(granted)
	}
	return ctx.JSON(200, response)
}

func (c *AuthController) Preferences(ctx *gc.Context) error {
	p, ok := authentication.From(ctx.Request)
	if !ok {
		return &gc.HTTPError{Status: 401, Code: "unauthenticated"}
	}
	if c.Security.Preferences == nil {
		return &gc.HTTPError{Status: 503, Code: "preferences_unavailable"}
	}
	var in profile.Preferences
	if err := ctx.DecodeJSON(&in); err != nil {
		return err
	}
	dir := filepath.Join(c.PublicDirectory, "assets", "locales")
	raw, err := os.ReadFile(filepath.Join(dir, "live", "manifest.json"))
	if errors.Is(err, os.ErrNotExist) {
		raw, err = os.ReadFile(filepath.Join(dir, "manifest.json"))
	}
	if err != nil {
		return &gc.HTTPError{Status: 503, Code: "languages_unavailable"}
	}
	var manifest filesystem.Manifest
	if json.Unmarshal(raw, &manifest) != nil || len(manifest.Catalogs) == 0 {
		return &gc.HTTPError{Status: 503, Code: "languages_unavailable"}
	}
	if err = c.Security.Preferences.Save(ctx.Request.Context(), p, in, slices.Collect(maps.Keys(manifest.Catalogs))); err != nil {
		if errors.Is(err, profile.ErrInvalid) {
			return &gc.HTTPError{Status: 422, Code: "invalid_preferences"}
		}
		return detailError(err)
	}
	return ctx.NoContent(204)
}
