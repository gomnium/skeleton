package locales

import (
	"embed"
	"encoding/json"
	"fmt"
	"github.com/gomnium/gomnium/locale"
	"github.com/gomnium/plugin-administration/backend/monitoringtext"
	"io/fs"
	"path/filepath"
	"strings"
)

//go:embed *.json
var files embed.FS

type dictionary struct {
	Name     string            `json:"name"`
	Messages map[string]string `json:"messages"`
}

func Source() (locale.State, error) {
	return WithPlugins(monitoringtext.Import)
}

func WithPlugins(importLocales func(*locale.State) error) (locale.State, error) {
	var config struct {
		Default  string
		Revision uint64
	}
	settings, err := files.ReadFile("publication.json")
	if err != nil {
		return locale.State{}, err
	}
	if err = json.Unmarshal(settings, &config); err != nil {
		return locale.State{}, err
	}
	paths, err := fs.Glob(files, "*.json")
	if err != nil {
		return locale.State{}, err
	}
	state := locale.EmptyState()
	state.Version = config.Revision
	dictionaries := map[string]dictionary{}
	for _, path := range paths {
		tag := strings.TrimSuffix(filepath.Base(path), ".json")
		if tag == "publication" {
			continue
		}
		data, err := files.ReadFile(path)
		if err != nil {
			return locale.State{}, err
		}
		var dict dictionary
		if err = json.Unmarshal(data, &dict); err != nil {
			return locale.State{}, fmt.Errorf("%s: %w", path, err)
		}
		language := locale.Language{Tag: tag, Name: dict.Name, Enabled: true, Default: tag == config.Default}
		if !language.Default {
			language.Fallback = config.Default
		}
		state.Languages[tag] = language

		dictionaries[tag] = dict
	}
	sourceDict, ok := dictionaries[config.Default]
	if !ok || len(sourceDict.Messages) == 0 {
		return locale.State{}, fmt.Errorf("missing default messages for %q", config.Default)
	}
	for key, text := range sourceDict.Messages {
		d := locale.Descriptor{Key: key, SourceLanguage: config.Default, Source: locale.Forms{Other: text}, Origin: locale.Application, Owner: "directory", Public: true, External: true}
		parts := strings.Split(key, ".")
		switch parts[0] {
		case "actions":
			d.Origin, d.Owner = locale.System, "common"
		case "ui":
			d.Origin, d.Owner = locale.System, "gomnium"
		case "models":
			d.Origin, d.Owner = locale.Model, parts[1]
		case "controllers":
			d.Origin, d.Owner = locale.Controller, parts[1]
		}
		state.Messages[key] = locale.Message{Descriptor: d, Revision: d.Revision()}
	}
	for tag, dict := range dictionaries {
		if tag == config.Default {
			continue
		}
		for key, text := range dict.Messages {
			msg, ok := state.Messages[key]
			if !ok {
				return locale.State{}, fmt.Errorf("%s: unknown source key %q", tag, key)
			}
			forms := locale.Forms{Other: text}
			state.Translations[locale.Pair{Key: key, Language: tag}] = locale.Translation{Key: key, Language: tag, Status: locale.Published, Revision: msg.Revision, PublishedRevision: msg.Revision, Content: forms, Published: forms}
		}
	}
	if err := importLocales(&state); err != nil {
		return locale.State{}, err
	}
	return state, nil
}
