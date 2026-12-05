package auth

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/gomnium/gomnium/application"
	"github.com/gomnium/gomnium/application/navigation"
	"github.com/gomnium/gomnium/application/profile"
	"github.com/gomnium/gomnium/auth"
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	gc "github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/locale/filesystem"
	"github.com/gomnium/skeleton/internal/gridkit"
)

type AuthController struct {
	PublicDirectory      string
	LiveCatalogDirectory string
	Security             *Runtime
	Applications         *application.Registry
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
	var source navigation.PageSource
	if c.Security.Navigation.DB != nil {
		source = c.Security.Navigation
	}
	projection, err := navigation.Project(ctx.Request.Context(), p, c.Security.Authorizer, c.Applications, source, PermissionKeys())
	if err != nil {
		return gridkit.DetailError(err)
	}
	response := map[string]any{"version": "1", "user": map[string]string{"id": p.User().ID}, "permissions": projection.Permissions}
	if c.Security.Preferences != nil {
		prefs, err := c.Security.Preferences.Read(ctx.Request.Context(), p)
		if err != nil {
			return gridkit.DetailError(err)
		}
		response["preferences"] = prefs
	}
	if c.Applications != nil {
		response["pages"] = projection.Pages
		response["applications"] = projection.Applications
	}
	return ctx.JSON(200, response)
}

func (c *AuthController) Menu(ctx *gc.Context) error {
	p, ok := authentication.From(ctx.Request)
	if !ok {
		return &gc.HTTPError{Status: 401, Code: "unauthenticated"}
	}
	entries, err := c.Security.Navigation.Menu(ctx.Request.Context(), p, c.Security.Authorizer, c.Applications.Pages())
	if err != nil {
		return gridkit.DetailError(err)
	}
	return ctx.JSON(200, entries)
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
	live := c.LiveCatalogDirectory
	if live == "" {
		live = filepath.Join(dir, "live")
	}
	languages, err := filesystem.Languages(live)
	if errors.Is(err, os.ErrNotExist) {
		languages, err = filesystem.Languages(dir)
	}
	if err != nil {
		return &gc.HTTPError{Status: 503, Code: "languages_unavailable"}
	}
	if err = c.Security.Preferences.Save(ctx.Request.Context(), p, in, languages); err != nil {
		if errors.Is(err, profile.ErrInvalid) {
			return &gc.HTTPError{Status: 422, Code: "invalid_preferences"}
		}
		return gridkit.DetailError(err)
	}
	return ctx.NoContent(204)
}
