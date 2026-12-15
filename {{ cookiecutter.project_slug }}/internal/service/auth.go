package service
{% if cookiecutter.include_web == "y" %}

import (
	"crypto/subtle"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AuthService validates API keys and issues JWT tokens.
type AuthService struct {
	jwtSecret string
	apiKey    string
}

// NewAuthService creates an AuthService with the configured credentials.
func NewAuthService(jwtSecret, apiKey string) *AuthService {
	return &AuthService{jwtSecret: jwtSecret, apiKey: apiKey}
}

// ValidateAPIKey checks the provided API key against the configured value.
// It fails closed when no API key is configured.
func (a *AuthService) ValidateAPIKey(key string) error {
	if a.apiKey == "" {
		return ErrInvalidAPIKey
	}
	if len(key) != len(a.apiKey) || subtle.ConstantTimeCompare([]byte(key), []byte(a.apiKey)) == 0 {
		return ErrInvalidAPIKey
	}
	return nil
}

// GenerateToken creates a JWT token for the given subject.
func (a *AuthService) GenerateToken(subject string) (string, error) {
	if a.jwtSecret == "" {
		return "", errors.New("jwt secret is not configured")
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": subject,
		"iat": now.Unix(),
		"exp": now.Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(a.jwtSecret))
}
{% endif %}
