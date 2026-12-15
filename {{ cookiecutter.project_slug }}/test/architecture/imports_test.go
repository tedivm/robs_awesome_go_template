package architecture_test

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type pkg struct {
	ImportPath  string   `json:"ImportPath"`
	Imports     []string `json:"Imports"`
	TestImports []string `json:"TestImports"`
}

func TestLayerBoundaries(t *testing.T) {
	cmd := exec.Command("go", "list", "-json", "{{ cookiecutter.import_path }}/internal/...")
	out, err := cmd.Output()
	require.NoError(t, err, "go list failed: %s", string(out))

	dec := json.NewDecoder(strings.NewReader(string(out)))
	rules := map[string][]string{
		"internal/model":      {"internal/service", "internal/handler", "internal/worker", "internal/app"},
		"internal/config":     {"internal/model", "internal/service", "internal/handler", "internal/worker", "internal/app"},
		"internal/service":    {"internal/handler", "internal/worker", "internal/app"},
		"internal/handler":    {"internal/worker", "internal/app"},
		"internal/middleware": {"internal/model", "internal/service", "internal/handler", "internal/worker", "internal/app"},
	}

	for dec.More() {
		var p pkg
		require.NoError(t, dec.Decode(&p))
		for from, forbidden := range rules {
			if !strings.Contains(p.ImportPath, "/"+from) {
				continue
			}
			imports := append(append([]string{}, p.Imports...), p.TestImports...)
			for _, imp := range imports {
				for _, f := range forbidden {
					assert.False(t, strings.Contains(imp, "/"+f),
						"%s must not import %s", p.ImportPath, imp)
				}
			}
		}
	}
}
