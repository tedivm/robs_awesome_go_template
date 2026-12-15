package handler_test

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"{{ cookiecutter.import_path }}/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOpenAPISnapshot pins the API contract. Regenerate the committed document
// with `just openapi` (or `UPDATE_SNAP=1 go test ./test/handler -run OpenAPI`).
func TestOpenAPISnapshot(t *testing.T) {
{% if cookiecutter.include_orm == "y" %}
	server := handler.NewServer(slog.Default(), nil)
{% else %}
	server := handler.NewServer(slog.Default())
{% endif %}
	api := handler.NewAPI(chi.NewRouter(), server, "{{ cookiecutter.project_name }}")
	got, err := json.MarshalIndent(api.OpenAPI(), "", "  ")
	require.NoError(t, err)
	got = append(got, '\n')

	path := filepath.Join("..", "..", "docs", "openapi.json")
	if os.Getenv("UPDATE_SNAP") == "1" {
		require.NoError(t, os.WriteFile(path, got, 0o644))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "run `just openapi` to create docs/openapi.json")
	assert.JSONEq(t, string(want), string(got))
}
