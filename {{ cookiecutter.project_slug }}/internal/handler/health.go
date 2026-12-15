package handler

import (
{% if cookiecutter.include_orm == "y" %}
	"context"
{% endif %}
	"encoding/json"
	"log/slog"
	"net/http"
{% if cookiecutter.include_orm == "y" %}
	"time"

	"github.com/uptrace/bun"
{% endif %}
)

// HealthCheck returns an HTTP handler that reports service health.
{% if cookiecutter.include_orm == "y" %}
// It checks database connectivity if a database is provided and returns 503
// when the database is unavailable.
func HealthCheck(db *bun.DB, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		health := map[string]string{"status": "ok"}
		status := http.StatusOK
		if db != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := db.PingContext(ctx); err != nil {
				health["status"] = "error"
				health["database"] = "connection failed"
				status = http.StatusServiceUnavailable
				logger.ErrorContext(r.Context(), "health check database ping failed", "error", err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(health)
	}
}
{% else %}
// It returns a simple OK response.
func HealthCheck(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}
{% endif %}
