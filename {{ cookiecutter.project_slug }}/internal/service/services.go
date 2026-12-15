package service

import (
	"log/slog"

	"{{ cookiecutter.import_path }}/internal/db"
)

// Services holds the service dependencies constructed once by the application
// composition root. Services are injected explicitly instead of using package
// globals, which keeps tests isolated and safe to run in parallel.
type Services struct {
	DB     *db.DB
	Logger *slog.Logger
	Items  *ItemService
{% if cookiecutter.include_web == "y" %}
	Auth *AuthService
{% endif %}
}

// NewServices constructs the service graph.
func NewServices(database *db.DB, logger *slog.Logger, jwtSecret, apiKey string) *Services {
	if logger == nil {
		logger = slog.Default()
	}
	services := &Services{
		DB:     database,
		Logger: logger,
		Items:  NewItemService(database.DB),
	}
{% if cookiecutter.include_web == "y" %}
	services.Auth = NewAuthService(jwtSecret, apiKey)
{% else %}
	_ = jwtSecret
	_ = apiKey
{% endif %}
	return services
}
