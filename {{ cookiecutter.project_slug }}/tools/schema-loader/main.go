// Command schema-loader prints the model-derived DDL. It is the external
// schema program Atlas (and scripts/generate-schema.sh) invokes.
package main

import (
	"flag"
	"fmt"
	"os"

	"{{ cookiecutter.import_path }}/internal/schema"
)

func main() {
	dialect := flag.String("dialect", "sqlite", "sqlite or postgres")
	out := flag.String("out", "", "output file (default stdout)")
	flag.Parse()

	ddl, err := schema.Generate(*dialect)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *out == "" {
		fmt.Print(ddl)
		return
	}
	if err := os.WriteFile(*out, []byte(ddl), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *out, err)
		os.Exit(1)
	}
}
