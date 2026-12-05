package locales

import (
	"embed"
	"strings"

	"github.com/gomnium/gomnium/locale"
	"github.com/gomnium/gomnium/locale/systemtext"
	"github.com/gomnium/plugin-administration/backend/monitoringtext"
)

//go:embed *.json
var files embed.FS

func Source() (locale.State, error) {
	return WithPlugins(monitoringtext.Import)
}

func WithPlugins(importLocales func(*locale.State) error) (locale.State, error) {
	return locale.ReadDictionaries(files, locale.DictionaryOptions{
		Owner: "directory", External: true,
		Bundles: []func(*locale.State) error{systemtext.Import, importLocales},
		Classify: func(key string) (locale.Origin, string) {
			prefix, rest, _ := strings.Cut(key, ".")
			owner, _, _ := strings.Cut(rest, ".")
			switch prefix {
			case "models":
				return locale.Model, owner
			case "controllers":
				return locale.Controller, owner
			}
			return "", ""
		},
	})
}
