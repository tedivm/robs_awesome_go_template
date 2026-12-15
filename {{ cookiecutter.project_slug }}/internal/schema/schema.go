// Package schema generates the SQLite and PostgreSQL DDL from the bun models.
package schema

import (
	"fmt"
	"strings"

	"{{ cookiecutter.import_path }}/internal/model"

	"ariga.io/atlas-provider-bun/bunschema"
)

// Models returns the model set the schema is generated from.
func Models() []any {
	return []any{&model.Item{}}
}

// Generate returns the DDL for dialect ("sqlite" or "postgres").
func Generate(dialect string) (string, error) {
	dialects := map[string]string{"sqlite": "sqlite", "postgres": "postgres"}
	d, ok := dialects[dialect]
	if !ok {
		return "", fmt.Errorf("unsupported dialect %q", dialect)
	}
	sql, err := bunschema.New(bunschema.Dialect(d)).Load(Models()...)
	if err != nil {
		return "", fmt.Errorf("load bun schema: %w", err)
	}
	sql = strings.TrimSpace(stripAtlasComments(sql))
	if sql != "" && !strings.HasSuffix(sql, ";") {
		sql += ";"
	}
	return sql + "\nCREATE INDEX IF NOT EXISTS idx_items_created_at ON items(created_at DESC);\n", nil
}

func stripAtlasComments(sql string) string {
	lines := strings.Split(sql, "\n")
	kept := lines[:0]
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "-- atlas:") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

// DownTables returns the drop order for the baseline's Down section.
func DownTables() []string {
	return []string{"items"}
}
