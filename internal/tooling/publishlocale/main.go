// Command publishlocale publishes the skeleton's version-controlled public UI copy.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/gomnium/gomnium/locale"
	"github.com/gomnium/gomnium/locale/filesystem"
	"github.com/gomnium/plugin-monitor/backend/monitoringtext"
)

type dictionary struct {
	Name     string            `json:"name"`
	Messages map[string]string `json:"messages"`
}

func publish(ctx context.Context, source, output string) error {
	var config struct {
		Default  string
		Revision uint64
	}
	settings, err := os.ReadFile(filepath.Join(source, "publication.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(settings, &config); err != nil {
		return err
	}
	paths, err := filepath.Glob(filepath.Join(source, "*.json"))
	if err != nil {
		return err
	}
	state := locale.EmptyState()
	state.Version = config.Revision
	dictionaries := map[string]dictionary{}
	for _, path := range paths {
		tag := strings.TrimSuffix(filepath.Base(path), ".json")
		if tag == "publication" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var dict dictionary
		if err = json.Unmarshal(data, &dict); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		language := locale.Language{Tag: tag, Name: dict.Name, Enabled: true, Default: tag == config.Default}
		if !language.Default {
			language.Fallback = config.Default
		}
		state.Languages[tag] = language
		defaults := monitoringtext.Messages(tag)
		if defaults != nil {
			maps.Copy(defaults, dict.Messages)
			dict.Messages = defaults
		}
		dictionaries[tag] = dict
	}
	sourceDict, ok := dictionaries[config.Default]
	if !ok || len(sourceDict.Messages) == 0 {
		return fmt.Errorf("missing default messages for %q", config.Default)
	}
	for key, text := range sourceDict.Messages {
		d := locale.Descriptor{Key: key, SourceLanguage: config.Default, Source: locale.Forms{Other: text}, Origin: locale.Application, Owner: "directory", Public: true}
		state.Messages[key] = locale.Message{Descriptor: d, Revision: d.Revision()}
	}
	for tag, dict := range dictionaries {
		if tag == config.Default {
			continue
		}
		for key, text := range dict.Messages {
			msg, ok := state.Messages[key]
			if !ok {
				return fmt.Errorf("%s: unknown source key %q", tag, key)
			}
			forms := locale.Forms{Other: text}
			state.Translations[locale.Pair{Key: key, Language: tag}] = locale.Translation{Key: key, Language: tag, Status: locale.Published, Revision: msg.Revision, PublishedRevision: msg.Revision, Content: forms, Published: forms}
		}
	}
	snapshot, err := locale.NewSnapshot(state)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(output, 0755); err != nil {
		return err
	}
	root, err := os.OpenRoot(output)
	if err != nil {
		return err
	}
	defer root.Close()
	publisher, err := filesystem.New(root)
	if err != nil {
		return err
	}
	_, err = publisher.Publish(ctx, snapshot)
	return err
}
func main() {
	if err := publish(context.Background(), "locales", "public/assets/locales"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
