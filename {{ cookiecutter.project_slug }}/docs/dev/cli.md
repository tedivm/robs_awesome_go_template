# CLI

The command-line interface uses [Cobra](https://github.com/spf13/cobra) and lives in `internal/cli` with the entry point in `cmd/cli`.

## Commands

```bash
just build-cli
just run-cli

./bin/cli version
./bin/cli migrate --help
./bin/cli migrate up
./bin/cli migrate down
./bin/cli migrate status
```

Migrate commands load configuration through `config.Load()` and validate it before opening the database. They use the same embedded goose provider, PostgreSQL advisory lock, and `database.migration_timeout` as startup migrations and `cmd/migrate`.

## Adding a command

1. Add a file under `internal/cli/` defining a `*cobra.Command`.
2. Register it in `NewRootCommand` in `internal/cli/root.go`.
3. Keep output testable and return errors from `RunE`; `main` logs and exits non-zero.
4. Add tests under `test/cli` if the command has non-trivial logic.
