# Rob's Awesome Go Template — Development tasks
# Run 'just' to see available tasks

test:
	@echo "Running template tests..."
	go run tests/test_template.go

test-verbose config:
	@echo "Running template tests (verbose)..."
	go run tests/test_template.go {{config}}

test-config config:
	@echo "Running template test: {{config}}"
	go run tests/test_template.go {{config}}

lint:
	@echo "Linting template files..."
	uv tool run ruff check hooks/ tests/

fmt:
	@echo "Formatting template files..."
	gofmt -w -s tests/
	uv tool run ruff format hooks/ tests/

validate:
	@echo "Validating cookiecutter.json..."
	uv run python -c "import json; json.load(open('cookiecutter.json'))" && echo "✓ cookiecutter.json is valid JSON"

all: validate lint test
