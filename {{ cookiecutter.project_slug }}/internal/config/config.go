package config

import (
	"fmt"
	"os"
	"strings"
{% if cookiecutter.include_orm == "y" or cookiecutter.include_web == "y" %}
	"errors"
{% endif %}

	"github.com/joho/godotenv"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// Config holds the application configuration.
type Config struct {
{% if cookiecutter.include_web == "y" %}
	Server   ServerConfig   `koanf:"server"`
{% endif %}{% if cookiecutter.include_orm == "y" %}
	Database DatabaseConfig `koanf:"database"`
{% endif %}{% if cookiecutter.include_workers == "y" %}
	Redis    RedisConfig    `koanf:"redis"`
{% endif %}
	Log      LogConfig      `koanf:"log"`
{% if cookiecutter.include_web == "y" %}
	Auth     AuthConfig     `koanf:"auth"`
	Cors     CorsConfig     `koanf:"cors"`
{% endif %}
}

{% if cookiecutter.include_web == "y" %}
// ServerConfig holds server configuration.
type ServerConfig struct {
	Port           int    `koanf:"port"`
	Environment    string `koanf:"environment"`
	ReadTimeout    int    `koanf:"read_timeout"`
	WriteTimeout   int    `koanf:"write_timeout"`
	RequestTimeout int    `koanf:"request_timeout"`
	RateLimit      int    `koanf:"rate_limit"`
}

{% endif %}{% if cookiecutter.include_orm == "y" %}
// DatabaseConfig holds database configuration.
type DatabaseConfig struct {
	Driver           string `koanf:"driver"`
	DSN              string `koanf:"dsn"`
	MaxOpenConns     int    `koanf:"max_open_conns"`
	MaxIdleConns     int    `koanf:"max_idle_conns"`
	ConnMaxLifetime  int    `koanf:"conn_max_lifetime"`
	MigrationTimeout int    `koanf:"migration_timeout"`
}

{% endif %}{% if cookiecutter.include_workers == "y" %}
// RedisConfig holds Redis configuration.
type RedisConfig struct {
	Addr     string `koanf:"addr"`
	Password string `koanf:"password"`
	DB       int    `koanf:"db"`
}

{% endif %}// LogConfig holds logging configuration.
type LogConfig struct {
	Level  string `koanf:"level"`
	Format string `koanf:"format"` // "json" or "text"
}

{% if cookiecutter.include_web == "y" %}
// AuthConfig holds authentication configuration.
// AuthMethod controls the authentication mode:
//   - "api_key": requires an API key to obtain JWT tokens (default)
//   - "none": disables authentication; only permitted in development
type AuthConfig struct {
	AuthMethod string `koanf:"auth_method"`
	JwtSecret  string `koanf:"jwt_secret"`
	APIKey     string `koanf:"api_key"`
}

// CorsConfig holds CORS configuration.
type CorsConfig struct {
	AllowedOrigins []string `koanf:"allowed_origins"`
	AllowedMethods []string `koanf:"allowed_methods"`
	AllowedHeaders []string `koanf:"allowed_headers"`
}
{% endif %}

const (
	// DevelopmentJWTSecret is the placeholder secret shipped in the default
	// development config. Production validation rejects it.
	DevelopmentJWTSecret = "dev-jwt-secret-change-me"
	// DevelopmentAPIKey is the placeholder API key shipped in the default
	// development config. Production validation rejects it.
	DevelopmentAPIKey = "dev-api-key-change-me"
)

// Validate checks the configuration for common misconfigurations.
func (c *Config) Validate() error {
{% if cookiecutter.include_web == "y" %}
	// Server validation
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server port must be between 1 and 65535, got %d", c.Server.Port)
	}
	if c.Server.ReadTimeout < 0 {
		return errors.New("server read_timeout cannot be negative")
	}
	if c.Server.WriteTimeout < 0 {
		return errors.New("server write_timeout cannot be negative")
	}
	if c.Server.RequestTimeout < 1 {
		return fmt.Errorf("server request_timeout must be at least 1, got %d", c.Server.RequestTimeout)
	}
	if c.Server.RateLimit < 1 {
		return fmt.Errorf("server rate_limit must be at least 1, got %d", c.Server.RateLimit)
	}

{% endif %}{% if cookiecutter.include_orm == "y" %}
	// Database validation
	switch c.Database.Driver {
	case "postgres":
		if c.Database.DSN == "" {
			return errors.New("postgres DSN is required when using postgres driver")
		}
	case "sqlite":
		// SQLite can use the configured file path or an in-memory DSN.
	default:
		return fmt.Errorf("unsupported database driver: %q", c.Database.Driver)
	}
	if c.Database.MaxOpenConns < 0 {
		return errors.New("database max_open_conns cannot be negative")
	}
	if c.Database.MaxIdleConns < 0 {
		return errors.New("database max_idle_conns cannot be negative")
	}
	if c.Database.ConnMaxLifetime < 0 {
		return errors.New("database conn_max_lifetime cannot be negative")
	}
	if c.Database.MigrationTimeout < 0 {
		return errors.New("database migration_timeout cannot be negative")
	}

{% endif %}	// Log validation
	switch c.Log.Level {
	case "debug", "info", "warn", "error", "trace":
		// Valid levels
	default:
		return fmt.Errorf("unsupported log level: %q", c.Log.Level)
	}
	switch c.Log.Format {
	case "json", "text":
		// Valid formats
	default:
		return fmt.Errorf("unsupported log format: %q", c.Log.Format)
	}
{% if cookiecutter.include_web == "y" %}

	// Auth validation fails closed: unknown methods and missing secrets are
	// errors. Disabling authentication is only permitted in development.
	switch c.Auth.AuthMethod {
	case "api_key":
		if c.Auth.JwtSecret == "" {
			return errors.New("auth.jwt_secret must be set when auth_method is api_key")
		}
		if c.Auth.APIKey == "" {
			return errors.New("auth.api_key must be set when auth_method is api_key")
		}
	case "none":
		if c.Server.Environment != "development" {
			return errors.New("auth_method=none is only permitted when server.environment is development")
		}
	default:
		return fmt.Errorf("unsupported auth_method: %q (must be api_key or none)", c.Auth.AuthMethod)
	}
{% endif %}

	return nil
}

// ValidateForProduction checks configuration for production readiness.
func (c *Config) ValidateForProduction() error {
	if err := c.Validate(); err != nil {
		return err
	}
{% if cookiecutter.include_orm == "y" %}

	// Require explicit DSN — don't allow defaults in production
	if c.Database.Driver == "sqlite" && c.Database.DSN == "app.db" {
		return errors.New("sqlite DSN should be explicitly set in production (default is CWD-relative)")
	}
	if c.Database.Driver == "postgres" && c.Database.DSN == "" {
		return errors.New("postgres DSN must be set in production")
	}
{% endif %}{% if cookiecutter.include_web == "y" %}

	// Production deployments must replace the development credentials.
	if c.Auth.AuthMethod == "none" {
		return errors.New("auth_method=none is not permitted in production")
	}
	if c.Auth.JwtSecret == DevelopmentJWTSecret {
		return errors.New("jwt_secret still uses the development default; set a real secret")
	}
	if c.Auth.APIKey == DevelopmentAPIKey {
		return errors.New("api_key still uses the development default; set a real key")
	}

	// Require non-default port
	if c.Server.Port == 8080 && c.Server.Environment == "production" {
		return errors.New("server port should be explicitly set in production")
	}
{% endif %}
	return nil
}

// Load loads configuration from file and environment variables.
// Config file paths are searched in order: explicit path via CONFIG_PATH env var,
// then configs/config.yaml relative to working directory.
func Load() (*Config, error) {
	k := koanf.New(".")

	configPath := os.Getenv("CONFIG_PATH")
	explicit := configPath != ""
	if configPath == "" {
		configPath = "configs/config.yaml"
	}
	if _, err := os.Stat(configPath); err == nil {
		if loadErr := k.Load(file.Provider(configPath), yaml.Parser()); loadErr != nil {
			return nil, fmt.Errorf("failed to load config file: %w", loadErr)
		}
	} else if explicit {
		return nil, fmt.Errorf("config file %q does not exist: %w", configPath, err)
	}

	// Load .env file into the process environment when present. Missing .env
	// is fine; a malformed file is an error.
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			return nil, fmt.Errorf("failed to load .env: %w", err)
		}
	}

	// Load environment variables with the APP_ prefix. A name containing "__"
	// is split into path segments, preserving single underscores inside each
	// segment. APP_SECTION__FIELD_NAME maps to section.field_name, while a name
	// with no "__" keeps the historical behavior of replacing every underscore
	// with a dot (APP_DATABASE_DSN -> database.dsn).
	if err := k.Load(env.Provider("APP_", ".", envKey), nil); err != nil {
		return nil, fmt.Errorf("failed to load env vars: %w", err)
	}

	// Apply defaults
	applyDefaults(k)

	// Unmarshal into config struct
	cfg := &Config{}
	if err := k.Unmarshal("", cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return cfg, nil
}

// envKey maps an APP_-prefixed environment variable to a Koanf key path.
func envKey(s string) string {
	key := strings.TrimPrefix(s, "APP_")
	if !strings.Contains(key, "__") {
		return strings.ToLower(strings.ReplaceAll(key, "_", "."))
	}
	parts := strings.Split(key, "__")
	for i := range parts {
		parts[i] = strings.ToLower(parts[i])
	}
	return strings.Join(parts, ".")
}

func applyDefaults(k *koanf.Koanf) {
{% if cookiecutter.include_web == "y" %}
	// Server defaults
	if !k.Exists("server.port") {
		k.Set("server.port", 8080)
	}
	if !k.Exists("server.environment") {
		k.Set("server.environment", "development")
	}
	if !k.Exists("server.read_timeout") {
		k.Set("server.read_timeout", 30)
	}
	if !k.Exists("server.write_timeout") {
		k.Set("server.write_timeout", 30)
	}
	if !k.Exists("server.request_timeout") {
		k.Set("server.request_timeout", 30)
	}
	if !k.Exists("server.rate_limit") {
		k.Set("server.rate_limit", 100)
	}

{% endif %}{% if cookiecutter.include_orm == "y" %}
	// Database defaults
	if !k.Exists("database.driver") {
		k.Set("database.driver", "sqlite")
	}
	if !k.Exists("database.dsn") {
		k.Set("database.dsn", "app.db")
	}
	if !k.Exists("database.max_open_conns") {
		k.Set("database.max_open_conns", 25)
	}
	if !k.Exists("database.max_idle_conns") {
		k.Set("database.max_idle_conns", 5)
	}
	if !k.Exists("database.conn_max_lifetime") {
		k.Set("database.conn_max_lifetime", 3600)
	}
	if !k.Exists("database.migration_timeout") {
		k.Set("database.migration_timeout", 300)
	}

{% endif %}{% if cookiecutter.include_workers == "y" %}
	// Redis defaults
	if !k.Exists("redis.addr") {
		k.Set("redis.addr", "localhost:6379")
	}
	if !k.Exists("redis.db") {
		k.Set("redis.db", 0)
	}

{% endif %}	// Log defaults
	if !k.Exists("log.level") {
		k.Set("log.level", "info")
	}
	if !k.Exists("log.format") {
		k.Set("log.format", "json")
	}
{% if cookiecutter.include_web == "y" %}

	// Auth defaults
	if !k.Exists("auth.auth_method") {
		k.Set("auth.auth_method", "api_key")
	}
	if !k.Exists("auth.jwt_secret") {
		k.Set("auth.jwt_secret", "")
	}
	if !k.Exists("auth.api_key") {
		k.Set("auth.api_key", "")
	}

	// CORS defaults
	if !k.Exists("cors.allowed_origins") {
		k.Set("cors.allowed_origins", []string{})
	}
	if !k.Exists("cors.allowed_methods") {
		k.Set("cors.allowed_methods", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"})
	}
	if !k.Exists("cors.allowed_headers") {
		k.Set("cors.allowed_headers", []string{"Content-Type", "Authorization"})
	}
{% endif %}
}
