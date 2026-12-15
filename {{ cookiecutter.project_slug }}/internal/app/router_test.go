package app

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"{{ cookiecutter.import_path }}/internal/config"
	"{{ cookiecutter.import_path }}/internal/handler"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testConfig() *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			Port:           8080,
			Environment:    "development",
			RequestTimeout: 30,
			RateLimit:      100,
		},
		Auth: config.AuthConfig{
			AuthMethod: "none",
			JwtSecret:  "test-secret",
			APIKey:     "test-key",
		},
	}
}

func testRouter(t *testing.T{% if cookiecutter.include_frontend == "y" %}, spa http.Handler{% endif %}) http.Handler {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
{% if cookiecutter.include_orm == "y" %}
	server := handler.NewServer(logger, nil)
{% else %}
	server := handler.NewServer(logger)
{% endif %}
{% if cookiecutter.include_orm == "y" and cookiecutter.include_frontend == "y" %}
	return newRouter(testConfig(), logger, server, nil, spa)
{% elif cookiecutter.include_orm == "y" %}
	return newRouter(testConfig(), logger, server, nil)
{% elif cookiecutter.include_frontend == "y" %}
	return newRouter(testConfig(), logger, server, spa)
{% else %}
	return newRouter(testConfig(), logger, server)
{% endif %}
}

func TestRouterAPI404UsesProblemJSON(t *testing.T) {
	r := testRouter(t{% if cookiecutter.include_frontend == "y" %}, nil{% endif %})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/problem+json")
	var problem map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &problem))
	assert.EqualValues(t, http.StatusNotFound, problem["status"])
}

func TestRouterHealth(t *testing.T) {
	r := testRouter(t{% if cookiecutter.include_frontend == "y" %}, nil{% endif %})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"ok"`)
}
{% if cookiecutter.include_frontend == "y" %}

func TestRouterSPAFallback(t *testing.T) {
	spa := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<html><body>app</body></html>")
	})
	r := testRouter(t, spa)
	req := httptest.NewRequest(http.MethodGet, "/app/chat", nil)
	req.Header.Set("Accept", "text/html")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "app")

	req = httptest.NewRequest(http.MethodGet, "/api/v1/missing", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/problem+json")
}
{% endif %}
