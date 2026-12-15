package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"{{ cookiecutter.import_path }}/internal/config"
	"{{ cookiecutter.import_path }}/internal/handler"
	"{{ cookiecutter.import_path }}/internal/middleware"
{% if cookiecutter.include_orm == "y" %}
	"{{ cookiecutter.import_path }}/internal/db"
{% endif %}

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

// slogLogger adapts slog.Logger to chi's LoggerInterface.
type slogLogger struct {
	*slog.Logger
}

func (l *slogLogger) Print(v ...any) {
	l.Info(fmt.Sprint(v...))
}

// noDirListing rejects directory requests before delegating to the file server.
func noDirListing(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func newRouter(cfg *config.Config, logger *slog.Logger, server *handler.Server{% if cookiecutter.include_orm == "y" %}, database *db.DB{% endif %}{% if cookiecutter.include_frontend == "y" %}, spa http.Handler{% endif %}) chi.Router {
	r := chi.NewMux()
	r.Use(chimw.Recoverer)
	r.Use(chimw.RequestID)
	r.Use(func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if id := chimw.GetReqID(req.Context()); id != "" {
				w.Header().Set("X-Request-ID", id)
			}
			h.ServeHTTP(w, req)
		})
	})
	r.Use(chimw.RequestLogger(&chimw.DefaultLogFormatter{Logger: &slogLogger{logger}}))
	r.Use(chimw.StripSlashes)
	r.Use(middleware.MetricsMiddleware())

{% if cookiecutter.include_frontend == "y" %}
	csp := "default-src 'self'; connect-src 'self' ws: wss:; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; style-src-attr 'self' 'unsafe-inline'"
{% else %}
	csp := "default-src 'self'"
{% endif %}
	r.Use(func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Content-Security-Policy", csp)
			h.ServeHTTP(w, req)
		})
	})

	timeout := time.Duration(cfg.Server.RequestTimeout) * time.Second
	r.Use(func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx, cancel := context.WithTimeout(req.Context(), timeout)
			defer cancel()
			h.ServeHTTP(w, req.WithContext(ctx))
		})
	})

	r.Use(middleware.CORS(middleware.CORSCfg{
		AllowedOrigins: cfg.Cors.AllowedOrigins,
		AllowedMethods: cfg.Cors.AllowedMethods,
		AllowedHeaders: cfg.Cors.AllowedHeaders,
	}))
	if cfg.Server.RateLimit > 0 {
		r.Use(chimw.ThrottleWithOpts(chimw.ThrottleOpts{
			Limit:          cfg.Server.RateLimit,
			BacklogTimeout: 60 * time.Second,
		}))
	}

	authOpts := middleware.AuthOpts{
		Secret:   cfg.Auth.JwtSecret,
		Disabled: cfg.Auth.AuthMethod == "none",
	}
{% if cookiecutter.include_frontend == "y" %}
	authOpts.ProtectedPrefixes = []string{"/api/"}
{% endif %}
	r.Use(middleware.Auth(authOpts))

	handler.NewAPI(r, server, "{{ cookiecutter.project_name }}")

{% if cookiecutter.include_orm == "y" %}
	if database != nil {
		r.Get("/health", handler.HealthCheck(database.DB, logger))
	} else {
		r.Get("/health", handler.HealthCheck(nil, logger))
	}
{% else %}
	r.Get("/health", handler.HealthCheck(logger))
{% endif %}
	r.Get("/metrics", middleware.MetricsHandler().ServeHTTP)

	staticDir := resolveStaticDir()
	r.Handle("/static/*", http.StripPrefix("/static/", noDirListing(http.FileServer(http.Dir(staticDir)))))

{% if cookiecutter.include_frontend == "y" %}
	if spa != nil {
		r.Handle("/_app/*", spa)
		r.Handle("/assets/*", spa)
	}
{% endif %}

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		if strings.HasPrefix(req.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"title":  "Not Found",
				"status": http.StatusNotFound,
				"detail": "no such API endpoint",
			})
			return
		}
{% if cookiecutter.include_frontend == "y" %}
		if spa != nil && (req.Method == http.MethodGet || req.Method == http.MethodHead) {
			if !strings.Contains(req.URL.Path, ".") && acceptsHTML(req) {
				spa.ServeHTTP(w, req)
				return
			}
			if req.URL.Path != "/" {
				spa.ServeHTTP(w, req)
				return
			}
		}
{% endif %}
		http.NotFound(w, req)
	})
	return r
}

{% if cookiecutter.include_frontend == "y" %}
func acceptsHTML(r *http.Request) bool {
	accept := r.Header.Get("Accept")
	return accept == "" || strings.Contains(accept, "text/html")
}
{% endif %}

func resolveStaticDir() string {
	if dir := os.Getenv("STATIC_PATH"); dir != "" {
		return dir
	}
	if _, err := os.Stat("static"); err == nil {
		return "static"
	}
	ex, _ := os.Executable()
	return filepath.Join(filepath.Dir(ex), "static")
}
