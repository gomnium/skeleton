package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gomnium/gomnium/locale"
	"github.com/gomnium/plugin-administration/backend"
	"github.com/gomnium/skeleton/locales"
)

type startupTestStore struct{ state locale.State }

func (s *startupTestStore) Load(context.Context) (locale.State, error) { return s.state.Clone(), nil }
func (s *startupTestStore) Update(_ context.Context, update func(*locale.State) error) error {
	next := s.state.Clone()
	if err := update(&next); err != nil {
		return err
	}
	if err := next.Validate(); err != nil {
		return err
	}
	if !reflect.DeepEqual(next, s.state) {
		next.Version++
		s.state = next
	}
	return nil
}
func TestTranslationStartup(t *testing.T) {
	ctx := t.Context()
	store := &startupTestStore{locale.EmptyState()}
	tr := administration.Translations{Editor: locale.Editor{Store: store}, Source: locales.Source, Directory: t.TempDir()}
	must(t, tr.Initialize(ctx, nil))
	if len(store.state.Messages) == 0 {
		t.Fatal("no messages imported")
	}
	value := locale.Forms{Other: "Testübersetzung"}
	must(t, tr.Editor.Save(ctx, "operator", store.state.Version, "de", "ui.save", value))
	version := store.state.Version
	must(t, tr.Initialize(ctx, nil))
	must(t, tr.Initialize(ctx, nil))
	if store.state.Version != version || store.state.Translations[locale.Pair{Language: "de", Key: "ui.save"}].Published != value {
		t.Fatal("restart changed saved translations")
	}
	_, err := os.Stat(filepath.Join(tr.Directory, "manifest.json"))
	must(t, err)
}

func TestTranslationClearFallsBackAfterRestart(t *testing.T) {
	ctx := t.Context()
	store := &startupTestStore{locale.EmptyState()}
	tr := administration.Translations{Editor: locale.Editor{Store: store}, Source: locales.Source, Directory: t.TempDir()}
	must(t, tr.Initialize(ctx, nil))
	must(t, tr.Editor.Add(ctx, "af", "Afrikaans"))
	const key = "actions.edit"
	must(t, tr.Editor.Save(ctx, "operator", store.state.Version, "af", key, locale.Forms{Other: "Wysig"}))
	must(t, tr.Editor.Save(ctx, "operator", store.state.Version, "af", key, locale.Forms{Other: "  "}))
	must(t, tr.Initialize(ctx, nil))
	view, err := tr.Editor.View(ctx, "af")
	must(t, err)
	for _, entry := range view.Entries {
		if entry.Key == key {
			if !entry.Missing || entry.Value.Other != "" {
				t.Fatalf("cleared entry: %+v", entry)
			}
			snap, err := locale.NewSnapshot(store.state)
			must(t, err)
			catalog, err := snap.Export("af")
			must(t, err)
			if catalog.Messages[key].Other != "Edit" {
				t.Fatalf("fallback: %+v", catalog.Messages[key])
			}
			return
		}
	}
	t.Fatal("missing common action")
}
