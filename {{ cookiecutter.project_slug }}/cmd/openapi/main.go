// Command openapi writes the generated Huma OpenAPI document to disk without
// configuration, a database, or a network listener.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"{{ cookiecutter.import_path }}/internal/handler"

	"github.com/go-chi/chi/v5"
)

func main() {
	out := flag.String("out", "docs/openapi.json", "path to write the OpenAPI JSON document")
	flag.Parse()

{% if cookiecutter.include_orm == "y" %}
	server := handler.NewServer(slog.Default(), nil)
{% else %}
	server := handler.NewServer(slog.Default())
{% endif %}
	api := handler.NewAPI(chi.NewRouter(), server, "{{ cookiecutter.project_name }}")

	doc, err := json.MarshalIndent(api.OpenAPI(), "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal OpenAPI document: %v\n", err)
		os.Exit(1)
	}
	doc = append(doc, '\n')

	if dir := filepath.Dir(*out); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "create output directory: %v\n", err)
			os.Exit(1)
		}
	}
	if err := os.WriteFile(*out, doc, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *out, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "wrote %s\n", *out)
}
