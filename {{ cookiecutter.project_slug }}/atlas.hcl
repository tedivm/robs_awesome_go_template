# Atlas project configuration for inspecting and diffing the model-derived
# baseline. Run every command from the repository root.
#
# The commit-time generator is scripts/generate-schema.sh, which invokes the
# same external schema program.

data "external_schema" "bun_sqlite" {
  program = [
    "go", "run", "-mod=readonly",
    "./tools/schema-loader",
    "--dialect", "sqlite",
  ]
}

data "external_schema" "bun_postgres" {
  program = [
    "go", "run", "-mod=readonly",
    "./tools/schema-loader",
    "--dialect", "postgres",
  ]
}

env "sqlite" {
  dev = "sqlite://file::memory:?cache=shared"
  bun = data.external_schema.bun_sqlite.url
  migration {
    dir    = "file://migrations/sqlite"
    format = "goose"
  }
}

env "postgres" {
  # CI sets ATLAS_PG_DEV_URL to a disposable database on the service container.
  dev = getenv("ATLAS_PG_DEV_URL") != "" ? getenv("ATLAS_PG_DEV_URL") : "docker://postgres/17/dev?search_path=public"
  bun = data.external_schema.bun_postgres.url
  migration {
    dir    = "file://migrations/pg"
    format = "goose"
  }
}
