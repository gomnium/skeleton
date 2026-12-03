// Package plugins contains shared wiring for the skeleton's directory domain.
package plugins

import (
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"

	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/server"
	appcontroller "github.com/gomnium/skeleton/controller"
	"github.com/gomnium/skeleton/models"
)

// BindGrids registers the selected controllers and delays grid construction
// until every enabled plugin has installed its routes.
func BindGrids(s *server.Server, resources []string, mount func(*router.Group, *controller.Bindings) error, build func() ([]*grid.Grid, error)) (func() error, error) {
	ds, err := appcontroller.Descriptors(resources...)
	if err != nil {
		return nil, err
	}
	bindings, err := controller.NewBindings(s.Router(), ds...)
	if err != nil {
		return nil, err
	}
	group, err := s.Router().SecureGroup("/api", router.GroupOptions{Tags: []string{authentication.APIKeyAccess}})
	if err != nil {
		return nil, err
	}
	if err = mount(group, bindings); err != nil {
		return nil, err
	}
	return func() error {
		if _, err := bindings.Finalize(); err != nil {
			return err
		}
		grids, err := build()
		if err != nil {
			return err
		}

		if err := s.RegisterLocaleMetadata(models.LocalizationDescriptors()...); err != nil {
			return err
		}
		for _, d := range ds {
			if err := s.RegisterLocaleMetadata(d.LocalizationDescriptors()...); err != nil {
				return err
			}
		}
		for _, g := range grids {
			s.RegisterGrid(g)
			if err := s.RegisterLocaleMetadata(g.LocalizationDescriptors()...); err != nil {
				return err
			}
		}
		return nil
	}, nil
}
