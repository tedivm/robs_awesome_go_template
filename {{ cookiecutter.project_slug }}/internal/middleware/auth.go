package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// ctxKey is the private context key type for authenticated user claims.
type ctxKey struct{}

var ctxKeyUser = ctxKey{}

// defaultPublicPaths are routes that bypass authentication by default.
var defaultPublicPaths = []string{
	"/health",
	"/metrics",
	"/static/",
	"/openapi.json",
	"/openapi.yaml",
	"/docs",
	"/docs/",
	"/schemas/",
	"/api/v1/auth/login",
}

// AuthOpts configures the Auth middleware.
type AuthOpts struct {
	// Secret is the JWT signing secret. Authentication fails closed when the
	// secret is empty unless Disabled is explicitly true.
	Secret string
	// Disabled turns authentication off. Only permitted in development and
	// validated at startup by config.Validate.
	Disabled bool
	// PublicPaths are routes that bypass authentication for ALL HTTP methods.
	// Defaults include: /health, /metrics, /static/, /openapi.json,
	// /openapi.yaml, /docs, /schemas/, /api/v1/auth/login.
	PublicPaths []string
	// PublicReadPaths are routes that bypass authentication for read-only methods
	// (GET, HEAD, OPTIONS) only. Write methods still require auth.
	PublicReadPaths []string
	// ProtectedPrefixes, when non-empty, limits enforcement to paths with one of
	// these prefixes. This lets an embedded SPA be served publicly while API
	// routes remain protected.
	ProtectedPrefixes []string
}

func isPublicPath(path string, publicPaths []string) bool {
	for _, p := range publicPaths {
		if path == p {
			return true
		}
		if strings.HasSuffix(p, "/") {
			if strings.HasPrefix(path, p) {
				return true
			}
		} else if strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

func hasPrefix(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if path == prefix || strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// GetClaimsFromContext extracts JWT claims from the request context.
func GetClaimsFromContext(ctx context.Context) (jwt.MapClaims, bool) {
	claims, ok := ctx.Value(ctxKeyUser).(jwt.MapClaims)
	return claims, ok
}

func writeProblem(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"title":  http.StatusText(status),
		"status": status,
		"detail": detail,
	})
}

// Auth returns middleware that validates JWT tokens from the Authorization header.
// Authentication fails closed unless opts.Disabled is explicitly true.
// Public paths (defaults + opts.PublicPaths) bypass authentication for all methods.
// Public read paths (opts.PublicReadPaths) bypass authentication for GET/HEAD/OPTIONS only.
func Auth(opts AuthOpts) func(http.Handler) http.Handler {
	allPublic := append(append([]string{}, defaultPublicPaths...), opts.PublicPaths...)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if opts.Disabled {
				next.ServeHTTP(w, r)
				return
			}
			if len(opts.ProtectedPrefixes) > 0 && !hasPrefix(r.URL.Path, opts.ProtectedPrefixes) {
				next.ServeHTTP(w, r)
				return
			}
			if isPublicPath(r.URL.Path, allPublic) {
				next.ServeHTTP(w, r)
				return
			}
			if isPublicPath(r.URL.Path, opts.PublicReadPaths) && isReadMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}
			if opts.Secret == "" {
				writeProblem(w, http.StatusInternalServerError, "authentication is not configured")
				return
			}

			auth := r.Header.Get("Authorization")
			if auth == "" {
				writeProblem(w, http.StatusUnauthorized, "missing authorization header")
				return
			}

			parts := strings.SplitN(auth, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				writeProblem(w, http.StatusUnauthorized, "invalid authorization header format")
				return
			}

			claims := jwt.MapClaims{}
			token, err := jwt.ParseWithClaims(parts[1], claims, func(token *jwt.Token) (any, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(opts.Secret), nil
			})
			if err != nil || !token.Valid {
				writeProblem(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			if _, ok := claims["exp"].(float64); !ok {
				writeProblem(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			if sub, _ := claims["sub"].(string); sub == "" {
				writeProblem(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), ctxKeyUser, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// isReadMethod returns true for HTTP methods considered read-only.
func isReadMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

// CORSCfg holds the configuration needed for CORS middleware.
type CORSCfg struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
}

func corsOriginAllowed(origins []string, origin string) bool {
	if origin == "" || len(origins) == 0 {
		return false
	}
	return slices.Contains(origins, "*") || slices.Contains(origins, origin)
}

// CORS returns middleware that sets CORS headers based on configuration.
func CORS(cfg CORSCfg) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" {
				w.Header().Add("Vary", "Origin")
			}

			allowed := corsOriginAllowed(cfg.AllowedOrigins, origin)
			if allowed {
				if len(cfg.AllowedOrigins) == 1 && cfg.AllowedOrigins[0] == "*" {
					w.Header().Set("Access-Control-Allow-Origin", "*")
				} else {
					w.Header().Set("Access-Control-Allow-Origin", origin)
				}
				w.Header().Set("Access-Control-Allow-Methods", strings.Join(cfg.AllowedMethods, ", "))
				w.Header().Set("Access-Control-Allow-Headers", strings.Join(cfg.AllowedHeaders, ", "))
			}

			if r.Method == http.MethodOptions {
				if !allowed {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				if requested := r.Header.Get("Access-Control-Request-Method"); requested != "" && len(cfg.AllowedMethods) > 0 && !slices.ContainsFunc(cfg.AllowedMethods, func(m string) bool {
					return strings.EqualFold(m, requested)
				}) {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
