package handler

import (
	"errors"

	"{{ cookiecutter.import_path }}/internal/service"

	"github.com/danielgtaylor/huma/v2"
)

// httpErr maps service sentinels onto one HTTP problem response. Unknown
// errors are logged and reported as 500 without leaking internals.
func (s *Server) httpErr(err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return huma.Error404NotFound("not found")
	case errors.Is(err, service.ErrInvalid):
		return huma.Error422UnprocessableEntity("invalid input")
	case errors.Is(err, service.ErrInvalidAPIKey):
		return huma.Error401Unauthorized("invalid api key")
	default:
		s.Logger.Error("request failed", "error", err)
		return huma.Error500InternalServerError("internal server error")
	}
}

// operation builds an OpenAPI operation with consistent metadata.
func operation(id, method, path, summary string, status int, secured bool) huma.Operation {
	op := huma.Operation{
		OperationID:   id,
		Method:        method,
		Path:          path,
		Summary:       summary,
		Tags:          []string{"items"},
		DefaultStatus: status,
	}
	if secured {
		security := map[string][]string{}
		security["bearer"] = []string{}
		op.Security = []map[string][]string{security}
	}
	return op
}
