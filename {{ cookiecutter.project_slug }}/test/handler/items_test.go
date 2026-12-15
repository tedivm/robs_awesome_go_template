package handler_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"{{ cookiecutter.import_path }}/internal/handler"
	"{{ cookiecutter.import_path }}/internal/middleware"
	"{{ cookiecutter.import_path }}/test/util"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTest(t *testing.T) *chi.Mux {
	t.Helper()
	env := util.NewTestEnv(t)
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	server := handler.NewServer(logger, env.Services)
	r := chi.NewRouter()
	handler.NewAPI(r, server, "Test")
	return r
}

func TestListItemsEmpty(t *testing.T) {
	r := setupTest(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/items", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestCreateAndListItems(t *testing.T) {
	r := setupTest(t)
	body := strings.NewReader(`{"name":"Test Item","description":"A test item"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/items", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/items", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestCreateItemValidation(t *testing.T) {
	r := setupTest(t)
	body := strings.NewReader(`{}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/items", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/problem+json")
}

func TestGetItemNotFound(t *testing.T) {
	r := setupTest(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/items/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeleteItemNotFound(t *testing.T) {
	r := setupTest(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/items/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateItemNotFound(t *testing.T) {
	r := setupTest(t)
	body := strings.NewReader(`{"name":"Updated"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/items/"+uuid.New().String(), body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAuthFlow(t *testing.T) {
	r := setupTest(t)
	body := strings.NewReader(`{"api_key":"test-api-key"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var loginResp struct{ Token string }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &loginResp))
	require.NotEmpty(t, loginResp.Token)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/items", nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.Token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
}

func setupTestWithAuth(t *testing.T) *chi.Mux {
	t.Helper()
	env := util.NewTestEnv(t)
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	server := handler.NewServer(logger, env.Services)
	r := chi.NewRouter()
	r.Use(middleware.Auth(middleware.AuthOpts{Secret: "test-secret"}))
	handler.NewAPI(r, server, "Test")
	return r
}

func TestAuthRejectsUnauthorized(t *testing.T) {
	r := setupTestWithAuth(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/items", strings.NewReader(`{"name":"Test","description":"Test"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/problem+json")
	assert.Contains(t, w.Body.String(), "missing authorization header")
}

func TestAuthRejectsInvalidToken(t *testing.T) {
	r := setupTestWithAuth(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/items", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid or expired token")
}

func TestAuthAllowsValidToken(t *testing.T) {
	r := setupTestWithAuth(t)
	body := strings.NewReader(`{"api_key":"test-api-key"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var loginResp struct{ Token string }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &loginResp))
	req = httptest.NewRequest(http.MethodGet, "/api/v1/items", nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.Token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
