//go:build tools

package models

// Keep the public build-time generator graph in go.mod/go.sum for readonly builds.
import _ "github.com/gomnium/gomnium/orm/generate"
