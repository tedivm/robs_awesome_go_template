package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) registerAuth(api huma.API) {
	op := operation("auth-login", http.MethodPost, "/api/v1/auth/login", "Log in with an API key", http.StatusOK, false)
	op.Tags = []string{"auth"}

	huma.Register(api, op, func(ctx context.Context, input *struct {
		Body struct {
			APIKey string `json:"api_key" required:"true" doc:"API key for authentication"`
		}
	}) (*struct {
		Body struct {
			Token string `json:"token" doc:"JWT token"`
		}
	}, error) {
		if err := s.Services.Auth.ValidateAPIKey(input.Body.APIKey); err != nil {
			return nil, s.httpErr(err)
		}
		token, err := s.Services.Auth.GenerateToken("service")
		if err != nil {
			return nil, s.httpErr(err)
		}
		return &struct {
			Body struct {
				Token string `json:"token" doc:"JWT token"`
			}
		}{Body: struct {
			Token string `json:"token" doc:"JWT token"`
		}{Token: token}}, nil
	})
}
