package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"{{ cookiecutter.import_path }}/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)


// isolateEnv clears ambient APP_/CONFIG_PATH variables so tests do not depend
// on the shell or CI integration job environment.
func isolateEnv(t *testing.T) {
	t.Helper()
	for _, entry := range os.Environ() {
		parts := strings.SplitN(entry, "=", 2)
		key := parts[0]
		if !strings.HasPrefix(key, "APP_") && key != "CONFIG_PATH" {
			continue
		}
		value, had := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			continue
		}
		keyCopy, valueCopy, hadCopy := key, value, had
		t.Cleanup(func() {
			if hadCopy {
				_ = os.Setenv(keyCopy, valueCopy)
			} else {
				_ = os.Unsetenv(keyCopy)
			}
		})
	}
}

func TestLoadDefaults(t *testing.T) {
	isolateEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("CONFIG_PATH", "")
	cfg, err := config.Load()
	require.NoError(t, err)

{% if cookiecutter.include_web == "y" %}
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, "development", cfg.Server.Environment)
	assert.Equal(t, 30, cfg.Server.RequestTimeout)
	assert.Equal(t, 100, cfg.Server.RateLimit)
{% endif %}{% if cookiecutter.include_orm == "y" %}
	assert.Equal(t, "sqlite", cfg.Database.Driver)
	assert.Equal(t, 300, cfg.Database.MigrationTimeout)
{% endif %}{% if cookiecutter.include_workers == "y" %}
	assert.Equal(t, "localhost:6379", cfg.Redis.Addr)
{% endif %}
	assert.Equal(t, "info", cfg.Log.Level)
	assert.Equal(t, "json", cfg.Log.Format)
{% if cookiecutter.include_web == "y" %}
	assert.Empty(t, cfg.Auth.JwtSecret)
	assert.Empty(t, cfg.Auth.APIKey)
	assert.Equal(t, "api_key", cfg.Auth.AuthMethod)
{% endif %}
}

func TestLoadFromEnv(t *testing.T) {
	isolateEnv(t)
	t.Chdir(t.TempDir())
{% if cookiecutter.include_web == "y" %}
	t.Setenv("APP_SERVER__PORT", "9090")
	t.Setenv("APP_SERVER__ENVIRONMENT", "production")
{% endif %}
	t.Setenv("APP_LOG__LEVEL", "debug")
	t.Setenv("APP_LOG__FORMAT", "json")

	cfg, err := config.Load()
	require.NoError(t, err)

{% if cookiecutter.include_web == "y" %}
	assert.Equal(t, 9090, cfg.Server.Port)
	assert.Equal(t, "production", cfg.Server.Environment)
{% endif %}
	assert.Equal(t, "debug", cfg.Log.Level)
	assert.Equal(t, "json", cfg.Log.Format)
}

func TestEnvKeyNestedPreservesUnderscores(t *testing.T) {
	isolateEnv(t)
	t.Chdir(t.TempDir())
{% if cookiecutter.include_web == "y" %}
	t.Setenv("APP_AUTH__JWT_SECRET", "nested-secret")
	t.Setenv("APP_AUTH__API_KEY", "nested-key")
	t.Setenv("APP_CORS__ALLOWED_METHODS", "GET")
{% endif %}{% if cookiecutter.include_orm == "y" %}
	t.Setenv("APP_DATABASE__MAX_OPEN_CONNS", "42")
{% endif %}{% if cookiecutter.include_workers == "y" %}
	t.Setenv("APP_REDIS__ADDR", "redis.internal:6379")
{% endif %}

	cfg, err := config.Load()
	require.NoError(t, err)
	assert.NotNil(t, cfg)

{% if cookiecutter.include_web == "y" %}
	assert.Equal(t, "nested-secret", cfg.Auth.JwtSecret)
	assert.Equal(t, "nested-key", cfg.Auth.APIKey)
{% endif %}{% if cookiecutter.include_orm == "y" %}
	assert.Equal(t, 42, cfg.Database.MaxOpenConns)
{% endif %}{% if cookiecutter.include_workers == "y" %}
	assert.Equal(t, "redis.internal:6379", cfg.Redis.Addr)
{% endif %}
}

func TestLoadFromConfigPath(t *testing.T) {
	isolateEnv(t)
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config.yaml")
{% if cookiecutter.include_web == "y" %}
	const yamlContent = `
server:
  port: 7070
  environment: test
  request_timeout: 15
  rate_limit: 50
{% if cookiecutter.include_orm == "y" %}
database:
  driver: postgres
  dsn: host=localhost dbname=test
  migration_timeout: 120
{% endif %}log:
  level: trace
  format: json
auth:
  auth_method: api_key
  jwt_secret: test-secret
  api_key: test-key
`
{% else %}
	const yamlContent = `
{% if cookiecutter.include_orm == "y" %}
database:
  driver: postgres
  dsn: host=localhost dbname=test
  migration_timeout: 120
{% endif %}log:
  level: trace
  format: json
`
{% endif %}
	require.NoError(t, os.WriteFile(configFile, []byte(yamlContent), 0o644))
	t.Setenv("CONFIG_PATH", configFile)
	t.Chdir(tmpDir)

	cfg, err := config.Load()
	require.NoError(t, err)

{% if cookiecutter.include_web == "y" %}
	assert.Equal(t, 7070, cfg.Server.Port)
	assert.Equal(t, "test", cfg.Server.Environment)
	assert.Equal(t, 15, cfg.Server.RequestTimeout)
	assert.Equal(t, "test-secret", cfg.Auth.JwtSecret)
{% endif %}{% if cookiecutter.include_orm == "y" %}
	assert.Equal(t, "postgres", cfg.Database.Driver)
	assert.Equal(t, "host=localhost dbname=test", cfg.Database.DSN)
	assert.Equal(t, 120, cfg.Database.MigrationTimeout)
{% endif %}
	assert.Equal(t, "trace", cfg.Log.Level)
	assert.Equal(t, "json", cfg.Log.Format)
}

func TestEnvOverridesFile(t *testing.T) {
	isolateEnv(t)
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config.yaml")
{% if cookiecutter.include_web == "y" %}
	const yamlContent = `
server:
  port: 7070
log:
  level: info
`
{% else %}
	const yamlContent = `
log:
  level: info
`
{% endif %}
	require.NoError(t, os.WriteFile(configFile, []byte(yamlContent), 0o644))
	t.Setenv("CONFIG_PATH", configFile)
	t.Chdir(tmpDir)
{% if cookiecutter.include_web == "y" %}
	t.Setenv("APP_SERVER__PORT", "9090")
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, 9090, cfg.Server.Port)
{% else %}
	t.Setenv("APP_LOG__LEVEL", "debug")
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, "debug", cfg.Log.Level)
{% endif %}
}

func TestMissingExplicitConfigFileReturnsError(t *testing.T) {
	isolateEnv(t)
	t.Setenv("CONFIG_PATH", "/nonexistent/config.yaml")
	_, err := config.Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not exist")
}

func TestMissingDefaultConfigFileIsOk(t *testing.T) {
	isolateEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("CONFIG_PATH", "")
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, "info", cfg.Log.Level)
{% if cookiecutter.include_web == "y" %}
	assert.Equal(t, 8080, cfg.Server.Port)
{% endif %}{% if cookiecutter.include_orm == "y" %}
	assert.Equal(t, "sqlite", cfg.Database.Driver)
{% endif %}
}

func validConfig() *config.Config {
	return &config.Config{
{% if cookiecutter.include_web == "y" %}
		Server: config.ServerConfig{
			Port:           8080,
			Environment:    "development",
			ReadTimeout:    30,
			WriteTimeout:   30,
			RequestTimeout: 30,
			RateLimit:      100,
		},
		Auth: config.AuthConfig{AuthMethod: "api_key", JwtSecret: "test-secret", APIKey: "test-api-key"},
		Cors: config.CorsConfig{
			AllowedOrigins: []string{"*"},
			AllowedMethods: []string{"GET", "POST"},
			AllowedHeaders: []string{"Content-Type"},
		},
{% endif %}{% if cookiecutter.include_orm == "y" %}
		Database: config.DatabaseConfig{
			Driver:           "sqlite",
			MaxOpenConns:     25,
			MaxIdleConns:     5,
			ConnMaxLifetime:  3600,
			MigrationTimeout: 300,
		},
{% endif %}
		Log: config.LogConfig{Level: "info", Format: "text"},
	}
}

func TestValidateValidConfig(t *testing.T) {
	require.NoError(t, validConfig().Validate())
}

func TestValidateInvalidLogLevel(t *testing.T) {
	cfg := validConfig()
	cfg.Log.Level = "invalid"
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "level")
}

{% if cookiecutter.include_web == "y" %}
func TestValidateRateLimitZero(t *testing.T) {
	cfg := validConfig()
	cfg.Server.RateLimit = 0
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rate_limit")
}

func TestValidateAuthMethod(t *testing.T) {
	for _, tc := range []struct {
		name    string
		method  string
		env     string
		secret  string
		apiKey  string
		wantErr string
	}{
		{name: "unknown method", method: "jwt", secret: "s", apiKey: "k", wantErr: "unsupported auth_method"},
		{name: "api_key missing secret", method: "api_key", apiKey: "k", wantErr: "jwt_secret"},
		{name: "api_key missing key", method: "api_key", secret: "s", wantErr: "api_key"},
		{name: "none in production", method: "none", env: "production", wantErr: "only permitted"},
		{name: "none in development", method: "none", env: "development"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Auth.AuthMethod = tc.method
			cfg.Auth.JwtSecret = tc.secret
			cfg.Auth.APIKey = tc.apiKey
			if tc.env != "" {
				cfg.Server.Environment = tc.env
			}
			err := cfg.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
			}
		})
	}
}

func TestValidateForProductionRejectsDevDefaults(t *testing.T) {
	cfg := validConfig()
	cfg.Server.Environment = "production"
	cfg.Server.Port = 9090
	cfg.Auth.JwtSecret = config.DevelopmentJWTSecret
	cfg.Auth.APIKey = config.DevelopmentAPIKey
	err := cfg.ValidateForProduction()
	require.Error(t, err)
}
{% endif %}

{% if cookiecutter.include_orm == "y" %}
func TestValidatePostgresWithoutDSN(t *testing.T) {
	cfg := validConfig()
	cfg.Database = config.DatabaseConfig{Driver: "postgres"}
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DSN")
}

func TestValidateUnsupportedDriver(t *testing.T) {
	cfg := validConfig()
	cfg.Database = config.DatabaseConfig{Driver: "mysql"}
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "driver")
}
{% endif %}
