package util_test

import (
	"io/fs"
	"sort"
	"testing"

	"{{ cookiecutter.import_path }}/migrations"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func migrationNames(t *testing.T, driver string) []string {
	t.Helper()
	fsys, err := migrations.For(driver)
	require.NoError(t, err)
	names := make([]string, 0)
	err = fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			names = append(names, path)
		}
		return nil
	})
	require.NoError(t, err)
	sort.Strings(names)
	return names
}

func TestDialectMigrationParity(t *testing.T) {
	pg := migrationNames(t, "postgres")
	sqlite := migrationNames(t, "sqlite")
	assert.Equal(t, pg, sqlite, "PostgreSQL and SQLite migration chains must match")
	require.NotEmpty(t, pg)
}

func TestUnsupportedMigrationDriver(t *testing.T) {
	_, err := migrations.For("mysql")
	require.Error(t, err)
}
