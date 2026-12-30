# Fulgur — Repository & AI Agent Rules

**Fulgur** is the fast Go CLI and built-in stdio MCP server for **Opala Consultoria**.

## 1. Stack & Layout

- **Language**: Go `1.23.8` (`github.com/mrpunkdasilva/fulgur`, module currently `github.com/mrpunkdasilva/opala-consultoria/fulgur` — keep consistent across imports).
- **CLI framework**: `github.com/spf13/cobra` (`cmd/`).
- **Core logic**: pure Go packages under `internal/`:
  - `internal/workspace/` — root auto-discovery, `kebab-case`, `PascalCase`, accent-folding slugifier.
  - `internal/checks/` — `CheckAmetista` & `CheckSecrets` structured policy gates.
  - `internal/scaffold/` — project, MVVM feature, Clean Architecture API, sprint, ADR, and case study generators.
  - `internal/status/` — Sprint task progress & blocker scanner.
  - `internal/ghlabels/` — Opala standard 34 GitHub labels via `gh` CLI.
  - `internal/mcp/` — stdio JSON-RPC 2.0 MCP server exposing all 10 tools (`opala_*`).
- **Agent workspace**:
  - `opencode.json` & `.mcp.json` — local MCP registration for Fulgur itself.
  - `.agents/skills/fulgur-cli/SKILL.md` — operating Fulgur safely via CLI or MCP.
  - `.agents/skills/fulgur-dev/SKILL.md` — adding new commands, MCP tools, and tests.
- **Docs**: `spec/docs/Writerside/` (JetBrains Writerside instance `spec/docs/Writerside/ds`).

## 2. Quick Commands

- `make test` — run `go test -v ./...`.
- `make vet` — run `go vet ./...`.
- `make build` — compile `./bin/fulgur`.
- `make install` — install `fulgur` to `$(go env GOPATH)/bin`.
- `make mcp` — start the stdio MCP server.
- `make pr-check` — run `vet`, `test`, and `build`.

## 3. Non-Negotiable Engineering Rules

1. **Zero duplicated logic**: every operation lives in `internal/*` and is wired into both `cmd/*` (CLI) and `internal/mcp/server.go` (MCP).
2. **Minimal dependencies**: prefer the Go standard library; justify any new dependency in a PR/ADR.
3. **Structured JSON parity**: CLI commands must support `--json` cleanly; MCP tools return indented JSON text inside `content` and set `isError: true` on failures.
4. **Tests required**: add or update Go unit tests (`*_test.go`) whenever changing checks, scaffolds, workspace helpers, or MCP tool handlers.
5. **Secrets hygiene**: never commit `.env` files, tokens, or private keys.
6. **English everywhere**: code, comments, docs, and commit messages are written in English using Conventional Commits.
