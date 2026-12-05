// Package gridkit selects the API prefix and machine access for Skeleton's
// business modules. The framework builds their declarations and view metadata.
package gridkit

import (
	"github.com/gomnium/gomnium/auth/middleware/authentication"
	"github.com/gomnium/gomnium/controller"
	"github.com/gomnium/gomnium/grid"
	"github.com/gomnium/gomnium/router"
	"github.com/gomnium/gomnium/server"
	"github.com/gomnium/skeleton/models"
)

func Mount(s *server.Server, defs controller.Manifest, build func(controller.Actions) ([]*grid.Grid, error)) (func() error, error) {
	if err := s.RegisterLocaleMetadata(models.LocalizationDescriptors()...); err != nil {
		return nil, err
	}
	return s.MountGrids("/api", router.GroupOptions{Tags: []string{authentication.APIKeyAccess}}, defs, build)
}
