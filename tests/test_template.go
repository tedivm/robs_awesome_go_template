// Template integration tests.
//
// Generates projects from each config in tests/*.yaml and validates:
//   - Required files exist and excluded files do not
//   - Generated Go code passes mod tidy, build, vet, and tests
//   - Generated justfile parses and exposes expected recipes
//   - Shell scripts pass syntax checks and are executable
//   - YAML files parse, GoReleaser/GolangCI configs validate, Compose configs validate
//   - No Jinja residue or known-broken strings remain
//   - Markdown relative links and documented `just` recipes resolve
//
// Usage:
//
//	go run tests/test_template.go
//	go run tests/test_template.go full
//	go run tests/test_template.go full bare library
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Config struct {
	DefaultContext map[string]string
	RequiredFiles  []string
	ExcludedFiles  []string
}

func main() {
	cwd, _ := os.Getwd()
	templateRoot := cwd

	configs, _ := filepath.Glob(filepath.Join(templateRoot, "tests", "*.yaml"))
	if len(os.Args) > 1 {
		filtered := make([]string, 0)
		for _, c := range configs {
			name := strings.TrimSuffix(filepath.Base(c), ".yaml")
			for _, arg := range os.Args[1:] {
				if arg == name {
					filtered = append(filtered, c)
					break
				}
			}
		}
		configs = filtered
	}
	if len(configs) == 0 {
		fmt.Println("No test configs found")
		os.Exit(1)
	}

	passed := 0
	failed := 0
	fmt.Println("Rob's Awesome Go Template — Test Suite")
	fmt.Println("========================================")
	fmt.Printf("Configs: %d\n\n", len(configs))
	for _, configPath := range configs {
		name := strings.TrimSuffix(filepath.Base(configPath), ".yaml")
		if runTest(templateRoot, configPath, name) {
			passed++
		} else {
			failed++
		}
	}
	fmt.Println("\n========================================")
	fmt.Printf("Results: %d passed, %d failed, %d total\n", passed, failed, passed+failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func runTest(templateRoot, configPath, name string) bool {
	fmt.Printf("=== Testing: %s ===\n", name)
	config, err := parseConfig(configPath)
	if err != nil {
		fmt.Printf("  ✗ Failed to parse config: %v\n", err)
		return false
	}
	projectName := config.DefaultContext["project_name"]
	expectedSlug := slugify(projectName)

	tmpDir, err := os.MkdirTemp("", "go-template-test-*")
	if err != nil {
		fmt.Printf("  ✗ Failed to create temp dir: %v\n", err)
		return false
	}
	defer os.RemoveAll(tmpDir)

	args := []string{templateRoot, "--no-input", "--overwrite-if-exists"}
	for k, v := range config.DefaultContext {
		args = append(args, fmt.Sprintf("%s=%s", k, v))
	}
	cmd := exec.Command("uv", append([]string{"tool", "run", "cookiecutter"}, args...)...)
	cmd.Dir = tmpDir
	if output, err := cmd.CombinedOutput(); err != nil {
		fmt.Printf("  ✗ Generation failed: %v\n%s\n", err, string(output))
		return false
	}
	projectDir := findProjectDir(tmpDir)
	if projectDir == "" {
		fmt.Printf("  ✗ Generated project directory not found\n")
		return false
	}
	actualSlug := filepath.Base(projectDir)
	fmt.Printf("  Project: %s\n", actualSlug)

	for _, relPath := range config.RequiredFiles {
		checkPath := strings.ReplaceAll(relPath, expectedSlug, actualSlug)
		if _, err := os.Stat(filepath.Join(projectDir, checkPath)); err != nil {
			fmt.Printf("  ✗ Missing required file: %s\n", checkPath)
			return false
		}
	}
	for _, relPath := range config.ExcludedFiles {
		checkPath := strings.ReplaceAll(relPath, expectedSlug, actualSlug)
		if _, err := os.Stat(filepath.Join(projectDir, checkPath)); err == nil {
			fmt.Printf("  ✗ Unexpected file present: %s\n", checkPath)
			return false
		}
	}
	if !checkFeatureFiles(projectDir, actualSlug, config.DefaultContext) {
		return false
	}
	fmt.Println("  ✓ File validation passed")

	if !runRequired(projectDir, "go", "mod", "tidy", "-diff") {
		return false
	}
	if !runRequired(projectDir, "go", "build", "./...") {
		return false
	}
	if !runRequired(projectDir, "go", "vet", "./...") {
		return false
	}
	if !runRequired(projectDir, "go", "test", "-count=1", "./...") {
		return false
	}
	fmt.Println("  ✓ Go build, vet, and tests passed")

	if !validateJustfile(projectDir, config.DefaultContext) {
		return false
	}
	if !validateScripts(projectDir) {
		return false
	}
	if !validateYAML(projectDir) {
		return false
	}
	if !validateExternalTools(projectDir) {
		return false
	}
	if !validateContent(projectDir) {
		return false
	}

	fmt.Printf("  ✓ %s: PASSED\n", name)
	return true
}

func runRequired(dir, name string, args ...string) bool {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("  ✗ %s %s failed: %v\n%s\n", name, strings.Join(args, " "), err, string(output))
		return false
	}
	return true
}

func checkFeatureFiles(projectDir, slug string, ctx map[string]string) bool {
	yes := func(key string) bool { return ctx[key] == "y" }
	web := yes("include_web")
	orm := yes("include_orm")
	cli := yes("include_cli") && orm
	workers := yes("include_workers")
	docker := yes("include_docker") && (web || cli || workers)
	frontend := yes("include_frontend") && web
	ai := yes("include_ai")
	openspec := yes("include_openspec")
	mustExist := func(rel string) bool {
		if _, err := os.Stat(filepath.Join(projectDir, rel)); err != nil {
			fmt.Printf("  ✗ Expected feature file missing: %s\n", rel)
			return false
		}
		return true
	}
	mustNotExist := func(rel string) bool {
		if _, err := os.Stat(filepath.Join(projectDir, rel)); err == nil {
			fmt.Printf("  ✗ Expected feature file should be absent: %s\n", rel)
			return false
		}
		return true
	}
	ok := true
	if web {
		ok = mustExist("internal/app/app.go") && ok
		ok = mustExist("docs/openapi.json") && ok
	} else {
		ok = mustNotExist("internal/app") && ok
		ok = mustNotExist("cmd/"+slug) && ok
		ok = mustNotExist("docs/openapi.json") && ok
	}
	if orm {
		ok = mustExist("internal/db/db.go") && ok
		ok = mustExist("migrations/embed.go") && ok
		ok = mustExist("cmd/migrate/main.go") && ok
	} else {
		ok = mustNotExist("internal/db") && ok
		ok = mustNotExist("internal/model") && ok
		ok = mustNotExist("migrations") && ok
		ok = mustNotExist("cmd/migrate") && ok
	}
	if cli {
		ok = mustExist("cmd/cli/main.go") && ok
	} else {
		ok = mustNotExist("cmd/cli") && ok
	}
	if workers {
		ok = mustExist("cmd/worker/main.go") && ok
	} else {
		ok = mustNotExist("internal/worker") && ok
	}
	if docker {
		ok = mustExist("Dockerfile") && ok
		ok = mustExist("docker-compose.yaml") && ok
	} else {
		ok = mustNotExist("Dockerfile") && ok
		ok = mustNotExist("docker-compose.yaml") && ok
	}
	if frontend {
		ok = mustExist("frontend/package.json") && ok
		ok = mustExist("frontend/package-lock.json") && ok
		ok = mustExist("cmd/"+slug+"/web.go") && ok
		ok = mustExist("cmd/"+slug+"/dist/.keep") && ok
		ok = mustExist("docs/dev/frontend.md") && ok
		ok = mustNotExist("internal/renderer") && ok
		ok = mustNotExist("test/template") && ok
	} else {
		ok = mustNotExist("frontend") && ok
		ok = mustNotExist("cmd/"+slug+"/web.go") && ok
		ok = mustNotExist("scripts/dev-local.sh") && ok
		ok = mustNotExist("scripts/test-e2e.sh") && ok
	}
	if ai {
		ok = mustExist("AGENTS.md") && ok
		ok = mustExist(".agents/skills/writing-go-tests/SKILL.md") && ok
	} else {
		ok = mustNotExist("AGENTS.md") && ok
		ok = mustNotExist(".agents") && ok
	}
	if openspec {
		ok = mustExist("openspec/config.yaml") && ok
	} else {
		ok = mustNotExist("openspec") && ok
	}
	return ok
}

func validateJustfile(projectDir string, ctx map[string]string) bool {
	if _, err := exec.LookPath("just"); err != nil {
		fmt.Println("  ✗ just is not installed; install it to validate generated justfiles")
		return false
	}
	cmd := exec.Command("just", "--justfile", filepath.Join(projectDir, "justfile"), "--summary")
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("  ✗ just --summary failed: %v\n%s\n", err, string(output))
		return false
	}
	recipes := map[string]bool{}
	for _, field := range strings.Fields(string(output)) {
		recipes[field] = true
	}
	web := ctx["include_web"] == "y"
	orm := ctx["include_orm"] == "y"
	cli := ctx["include_cli"] == "y" && orm
	workers := ctx["include_workers"] == "y"
	docker := ctx["include_docker"] == "y" && (web || cli || workers)
	frontend := ctx["include_frontend"] == "y" && web
	expect := map[string]bool{"test": true, "lint": true, "fmt": true, "vet": true}
	if web {
		expect["build"] = true
		expect["run"] = true
		expect["dev"] = true
		expect["openapi"] = true
		expect["openapi-check"] = true
	}
	if orm {
		expect["migrate-apply"] = true
		expect["migrate-plan"] = true
		expect["migrate-down"] = true
		expect["migrate-create"] = true
		expect["schema-check"] = true
	}
	if cli {
		expect["build-cli"] = true
		expect["run-cli"] = true
	}
	if workers {
		expect["run-workers"] = true
	}
	if docker {
		expect["docker-build"] = true
		expect["docker-up"] = true
		expect["docker-down"] = true
	}
	if frontend {
		expect["frontend-build"] = true
		expect["frontend-clean"] = true
		expect["test-component"] = true
		expect["lint-testids"] = true
		expect["test-e2e"] = true
	}
	for recipe := range expect {
		if !recipes[recipe] {
			fmt.Printf("  ✗ justfile missing expected recipe %q\n", recipe)
			return false
		}
	}
	fmt.Println("  ✓ justfile parsed and expected recipes present")
	return true
}

func validateScripts(projectDir string) bool {
	scriptsDir := filepath.Join(projectDir, "scripts")
	entries, err := os.ReadDir(scriptsDir)
	if os.IsNotExist(err) {
		return true
	}
	if err != nil {
		fmt.Printf("  ✗ read scripts: %v\n", err)
		return false
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sh") {
			continue
		}
		path := filepath.Join(scriptsDir, entry.Name())
		info, err := os.Stat(path)
		if err != nil {
			fmt.Printf("  ✗ stat %s: %v\n", path, err)
			return false
		}
		if info.Mode()&0o111 == 0 {
			fmt.Printf("  ✗ script is not executable: scripts/%s\n", entry.Name())
			return false
		}
		cmd := exec.Command("bash", "-n", path)
		if output, err := cmd.CombinedOutput(); err != nil {
			fmt.Printf("  ✗ bash -n scripts/%s failed: %v\n%s\n", entry.Name(), err, string(output))
			return false
		}
	}
	fmt.Println("  ✓ shell scripts executable and syntax-valid")
	return true
}

func validateYAML(projectDir string) bool {
	var files []string
	for _, pattern := range []string{
		".github/workflows/*.yaml", ".github/*.yaml", "docker-compose*.yaml",
		".golangci.yml", ".pre-commit-config.yaml", ".goreleaser.yaml",
		"configs/config.yaml", "openspec/config.yaml",
	} {
		matches, _ := filepath.Glob(filepath.Join(projectDir, pattern))
		files = append(files, matches...)
	}
	if len(files) == 0 {
		return true
	}
	sort.Strings(files)
	for _, f := range files {
		if !validateOneYAML(f) {
			return false
		}
	}
	fmt.Println("  ✓ YAML files parsed")
	return true
}

func validateOneYAML(file string) bool {
	// Prefer the system Python's PyYAML when available; otherwise use uv.
	candidates := [][]string{
		{"python3", "-c", "import sys, yaml; yaml.safe_load(open(sys.argv[1]))", file},
		{"uv", "run", "--with", "pyyaml", "python", "-c", "import sys, yaml; yaml.safe_load(open(sys.argv[1]))", file},
	}
	var lastOutput []byte
	var lastErr error
	for _, args := range candidates {
		cmd := exec.Command(args[0], args[1:]...)
		output, err := cmd.CombinedOutput()
		if err == nil {
			return true
		}
		lastOutput, lastErr = output, err
	}
	fmt.Printf("  ✗ YAML parse failed for %s: %v\n%s\n", file, lastErr, string(lastOutput))
	return false
}

func validateExternalTools(projectDir string) bool {
	if exists(filepath.Join(projectDir, ".goreleaser.yaml")) {
		if _, err := exec.LookPath("goreleaser"); err == nil {
			// GoReleaser checks the repository context for SCM release config.
			initCmd := exec.Command("git", "init", "-q")
			initCmd.Dir = projectDir
			_ = initCmd.Run()
			remoteCmd := exec.Command("git", "remote", "add", "origin", "https://github.com/example/"+filepath.Base(projectDir)+".git")
			remoteCmd.Dir = projectDir
			_ = remoteCmd.Run()
			if !runRequired(projectDir, "goreleaser", "check") {
				return false
			}
		} else {
			fmt.Println("  ⚠ goreleaser not installed; skipping goreleaser check")
		}
	}
	if exists(filepath.Join(projectDir, ".golangci.yml")) {
		if _, err := exec.LookPath("golangci-lint"); err == nil {
			if !runRequired(projectDir, "golangci-lint", "config", "verify") {
				return false
			}
		} else {
			fmt.Println("  ⚠ golangci-lint not installed; skipping config verify")
		}
	}
	if exists(filepath.Join(projectDir, ".pre-commit-config.yaml")) {
		if _, err := exec.LookPath("pre-commit"); err == nil {
			if !runRequired(projectDir, "pre-commit", "validate-config", ".pre-commit-config.yaml") {
				return false
			}
		}
	}
	composeFiles, _ := filepath.Glob(filepath.Join(projectDir, "docker-compose*.yaml"))
	if len(composeFiles) > 0 {
		if _, err := exec.LookPath("docker"); err == nil {
			for _, compose := range composeFiles {
				cmd := exec.Command("docker", "compose", "-f", compose, "config")
				cmd.Dir = projectDir
				cmd.Env = append(os.Environ(),
					"DB_PASSWORD=postgres",
					"DEV_DB_PASSWORD=postgres",
					"APP_AUTH__JWT_SECRET=test-secret",
					"APP_AUTH__API_KEY=test-api-key",
				)
				if output, err := cmd.CombinedOutput(); err != nil {
					fmt.Printf("  ✗ docker compose config failed for %s: %v\n%s\n", filepath.Base(compose), err, string(output))
					return false
				}
			}
		} else {
			fmt.Println("  ⚠ docker not installed; skipping compose config validation")
		}
	}
	fmt.Println("  ✓ external configuration checks passed")
	return true
}

var (
	forbiddenStrings = []string{
		"APP_AUTH_JWT_SECRET", "APP_CORS_ALLOWED_ORIGINS", "set dotenv :=",
		"env.get(", "'@echo", "--new-only", "ProcessWithin", "scanignore",
		"bun.Slice", "asynq.Schedule", "ErrorWrap", "redis.Opt",
	}
	justCommandRe  = regexp.MustCompile("`just ([a-zA-Z0-9_-]+)")
	markdownLinkRe = regexp.MustCompile(`\]\(([^)]+)\)`)
)

func validateContent(projectDir string) bool {
	var justRecipes map[string]bool
	if out, err := exec.Command("just", "--justfile", filepath.Join(projectDir, "justfile"), "--summary").Output(); err == nil {
		justRecipes = map[string]bool{}
		for _, f := range strings.Fields(string(out)) {
			justRecipes[f] = true
		}
	}
	err := filepath.WalkDir(projectDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".sum") || strings.HasSuffix(path, "package-lock.json") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || strings.ContainsRune(string(data), '\x00') {
			return nil
		}
		text := string(data)
		rel, _ := filepath.Rel(projectDir, path)
		if strings.Contains(text, "{{ cookiecutter") || strings.Contains(text, "{% raw %}") || strings.Contains(text, "{% endraw %}") {
			return fmt.Errorf("Jinja residue in %s", rel)
		}
		for _, bad := range forbiddenStrings {
			if strings.Contains(text, bad) {
				return fmt.Errorf("known-broken string %q in %s", bad, rel)
			}
		}
		if strings.HasSuffix(path, ".md") {
			for _, m := range markdownLinkRe.FindAllStringSubmatch(text, -1) {
				target := strings.TrimSpace(m[1])
				if target == "" || strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
					continue
				}
				target = strings.Split(target, "#")[0]
				if target == "" || strings.HasPrefix(target, "/") {
					continue
				}
				if _, err := os.Stat(filepath.Join(filepath.Dir(path), target)); err != nil {
					return fmt.Errorf("broken markdown link %q in %s", m[1], rel)
				}
			}
			if justRecipes != nil {
				for _, m := range justCommandRe.FindAllStringSubmatch(text, -1) {
					if !justRecipes[m[1]] {
						return fmt.Errorf("documented just recipe %q not present in justfile (%s)", m[1], rel)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		fmt.Printf("  ✗ %v\n", err)
		return false
	}
	fmt.Println("  ✓ content checks passed")
	return true
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func findProjectDir(tmpDir string) string {
	entries, _ := os.ReadDir(tmpDir)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(tmpDir, entry.Name())
		if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
			return path
		}
	}
	return ""
}

func slugify(name string) string {
	re := regexp.MustCompile(`[^a-z0-9]`)
	result := strings.ToLower(name)
	result = re.ReplaceAllString(result, "_")
	result = regexp.MustCompile(`_+`).ReplaceAllString(result, "_")
	return strings.Trim(result, "_")
}

func parseConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	config := &Config{DefaultContext: make(map[string]string)}
	var section string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line == "default_context:" {
			section = "context"
			continue
		}
		if line == "required_files:" {
			section = "required"
			continue
		}
		if line == "excluded_files:" {
			section = "excluded"
			continue
		}
		if section == "context" && strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			config.DefaultContext[strings.TrimSpace(parts[0])] = strings.Trim(strings.TrimSpace(parts[1]), "\"'")
			continue
		}
		if (section == "required" || section == "excluded") && strings.HasPrefix(line, "- ") {
			item := strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "- ")), "\"'")
			if section == "required" {
				config.RequiredFiles = append(config.RequiredFiles, item)
			} else {
				config.ExcludedFiles = append(config.ExcludedFiles, item)
			}
		}
	}
	return config, scanner.Err()
}
