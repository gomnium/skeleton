// Command publishlocale publishes the skeleton's version-controlled public UI copy.
package main

import (
	"context"
	"fmt"
	"github.com/gomnium/skeleton/locales"
	"os"

	"github.com/gomnium/gomnium/locale"
	"github.com/gomnium/gomnium/locale/filesystem"
)

func publish(ctx context.Context, output string) error {
	state, err := locales.Source()
	if err != nil {
		return err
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
	if err := publish(context.Background(), "public/assets/locales"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
