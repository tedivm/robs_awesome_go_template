# OpenSpec

This project is configured for [OpenSpec](https://github.com/Fission-AI/OpenSpec)
spec-driven changes. `config.yaml` holds project context and per-artifact rules.

Install the CLI and generate tool-specific workflow instructions with your
preferred agent integration instead of copying generated skills into the repo:

```bash
openspec init --tools opencode   # or your agent's tool id
```

Typical workflow:

```bash
openspec new change <name>
openspec status --change <name>
openspec archive <name>
```

See `../AGENTS.md` for implementation conventions.
