// Package migrations embeds the PostgreSQL and SQLite goose migration chains so
// the application and migration commands can apply them from any working
// directory, including the distroless image.
package migrations

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed pg/*.sql sqlite/*.sql
var files embed.FS

// For returns the embedded migration directory for a database driver.
func For(driver string) (fs.FS, error) {
	switch driver {
	case "postgres":
		return fs.Sub(files, "pg")
	case "sqlite":
		return fs.Sub(files, "sqlite")
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}
}
