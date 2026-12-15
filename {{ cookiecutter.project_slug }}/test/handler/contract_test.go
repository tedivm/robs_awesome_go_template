package handler_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"{{ cookiecutter.import_path }}/internal/handler"
	"{{ cookiecutter.import_path }}/internal/middleware"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pathOperations(item *huma.PathItem) []*huma.Operation {
	return []*huma.Operation{
		item.Get, item.Put, item.Post, item.Delete, item.Options, item.Head, item.Patch, item.Trace,
	}
}

var pathParamPattern = regexp.MustCompile(`\{[^}]+\}`)

func TestEverySecuredOperationRequiresAuth(t *testing.T) {
	router := chi.NewRouter()
	server := handler.NewServer(slog.Default(), nil)
	api := handler.NewAPI(router, server, "Test")
	authed := middleware.Auth(middleware.AuthOpts{Secret: "contract-test-secret"})(router)

	secured := 0
	for path, item := range api.OpenAPI().Paths {
		for _, op := range pathOperations(item) {
			if op == nil || len(op.Security) == 0 {
				continue
			}
			secured++
			target := pathParamPattern.ReplaceAllString(path, uuid.NewString())
			req := httptest.NewRequest(op.Method, target, nil)
			w := httptest.NewRecorder()
			authed.ServeHTTP(w, req)
			assert.Equal(t, http.StatusUnauthorized, w.Code, "%s %s must reject anonymous callers", op.Method, path)
			assert.Contains(t, w.Header().Get("Content-Type"), "application/problem+json")

			var problem map[string]any
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &problem), "%s %s body: %s", op.Method, path, w.Body.String())
			assert.EqualValues(t, http.StatusUnauthorized, problem["status"])
		}
	}
	require.Positive(t, secured, "OpenAPI document should contain secured operations")
}

func TestInvalidInputReturns422(t *testing.T) {
	r := setupTest(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/items", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code, "body: %s", w.Body.String())
	assert.Contains(t, w.Header().Get("Content-Type"), "application/problem+json")
}
