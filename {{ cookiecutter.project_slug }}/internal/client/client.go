package client

// This package provides a type-safe HTTP client generated from the OpenAPI spec.
//
// Regenerate the spec with `just openapi` (writes docs/openapi.json), then run:
//   go generate ./...
//
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -package client ../../docs/openapi.json > client.gen.go
