package handler_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
{% if cookiecutter.include_orm == "y" %}
	"{{ cookiecutter.import_path }}/test/util"
{% endif %}

	"{{ cookiecutter.import_path }}/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthCheck(t *testing.T) {
{% if cookiecutter.include_orm == "y" %}
	env := util.NewTestEnv(t)
	r := chi.NewRouter()
	r.Get("/health", handler.HealthCheck(env.DB.DB, slog.Default()))
{% else %}
	r := chi.NewRouter()
	r.Get("/health", handler.HealthCheck(slog.Default()))
{% endif %}
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var result map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	assert.Equal(t, "ok", result["status"])
}
{% if cookiecutter.include_orm == "y" %}

func TestHealthCheckNilDB(t *testing.T) {
	r := chi.NewRouter()
	r.Get("/health", handler.HealthCheck(nil, slog.Default()))
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHealthCheckUnavailableDatabase(t *testing.T) {
	env := util.NewTestEnv(t)
	require.NoError(t, env.DB.Close())
	r := chi.NewRouter()
	r.Get("/health", handler.HealthCheck(env.DB.DB, slog.Default()))
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	var result map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	assert.Equal(t, "error", result["status"])
}
{% endif %}
