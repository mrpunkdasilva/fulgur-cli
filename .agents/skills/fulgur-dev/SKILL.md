---
name: fulgur-dev
description: >-
  Develops and extends the Fulgur Go CLI and MCP server. Use when adding new Cobra
  commands, internal packages, MCP tools, JSON schemas, unit tests, or Writerside docs
  inside the Fulgur repository.
---

# Fulgur Maintainer & Developer

Keep **Fulgur** fast, zero-bloat, well-tested, and synchronized across CLI, MCP, and docs.

## Architecture Contract

```text
cmd/*.go           (Cobra flags, --json / human formatting)
   \
    +--> internal/<pkg>/   (Single source of truth — pure Go logic)
   /
internal/mcp/      (JSON-RPC 2.0 stdio server, tool schema + handler)
```

## Checklist for Adding a New Capability

1. **Core logic (`internal/<pkg>/`)**: implement a pure Go function returning a typed struct (with `json` tags) and a clear `error`.
2. **CLI command (`cmd/`)**: wire flags with Cobra, support `--json`, reuse `failCmd` / `printJSON`, and use exit code `2` for policy-gate failures.
3. **MCP tool (`internal/mcp/server.go`)**: register a `toolSpec` using `s.addTool(...)` with accurate `InputSchema`, `Description`, and `Handler` delegating directly to `internal/<pkg>/`.
4. **Unit tests (`*_test.go`)**: cover happy path, validation/error path, and MCP `tools/list` / `tools/call` when tool count or behavior changes.
5. **Docs sync**: update `README.md`, `.agents/skills/fulgur-cli/SKILL.md`, and `spec/docs/Writerside/` in the same PR.
6. **Verify**: run `make pr-check` (`go vet ./...`, `go test -v ./...`, `go build -o bin/fulgur .`).

## Rules

- Keep dependencies minimal (prefer Go stdlib over heavy packages).
- Keep all code, comments, docs, and commit messages in English.
- Never duplicate business logic between `cmd/` and `internal/mcp/`.
