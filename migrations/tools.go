//go:build tools

package migrations

// Offline Ent/Atlas planning supplies only a target server-version metadata row.
import _ "github.com/DATA-DOG/go-sqlmock"
