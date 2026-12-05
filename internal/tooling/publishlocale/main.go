// Command publishlocale publishes the skeleton's version-controlled public UI copy.
package main

import (
	"context"
	"fmt"
	"github.com/gomnium/skeleton/locales"
	"os"

	"github.com/gomnium/gomnium/locale/filesystem"
)

func publish(ctx context.Context, output string) error {
	state, err := locales.Source()
	if err != nil {
		return err
	}
	return filesystem.PublishDirectory(ctx, output, state)
}
func main() {
	if err := publish(context.Background(), "frontend/public/assets/locales"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
