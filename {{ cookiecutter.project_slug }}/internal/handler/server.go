package handler

import (
	"log/slog"
{% if cookiecutter.include_orm == "y" %}

	"{{ cookiecutter.import_path }}/internal/service"
{% endif %}

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
)

// Config returns the Huma configuration shared by the server, tests, and the
// OpenAPI generator. Optional body fields must be marked explicitly so that
// forgetting a tag rejects too much instead of accepting too much.
func Config(title string) huma.Config {
	cfg := huma.DefaultConfig(title, "1.0.0")
	cfg.FieldsOptionalByDefault = false
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearer": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
			Description:  "JWT issued by /api/v1/auth/login",
		},
	}
	return cfg
}

// Server owns the dependencies used by HTTP operations.
type Server struct {
	Logger *slog.Logger
{% if cookiecutter.include_orm == "y" %}
	Services *service.Services
{% endif %}
}

{% if cookiecutter.include_orm == "y" %}
// NewServer constructs the HTTP server dependencies.
func NewServer(logger *slog.Logger, services *service.Services) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{Logger: logger, Services: services}
}
{% else %}
// NewServer constructs the HTTP server dependencies.
func NewServer(logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{Logger: logger}
}
{% endif %}

// Register adds every API route to the given Huma API.
func (s *Server) Register(api huma.API) {
{% if cookiecutter.include_orm == "y" %}
	s.registerAuth(api)
	s.registerItems(api)
{% else %}
	_ = api
{% endif %}
}

// NewAPI builds the API on the given router and registers every route.
func NewAPI(router chi.Router, server *Server, title string) huma.API {
	api := humachi.New(router, Config(title))
	server.Register(api)
	return api
}
