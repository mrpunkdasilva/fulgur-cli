# Fulgur Documentation

**Lady Fulgur** (`fulgur`, named after *Fulgurite*, lightning-formed glass) is the fast Go CLI, Steampunk TUI, and built-in stdio **MCP server** for **Opala Consultoria**.

She replaces loose shell scripts with a single, tested, cross-platform binary that both humans and AI agents can invoke identically.

## Guides

- [CLI-Guide.md](CLI-Guide.md) — installation, global flags, and every subcommand.
- [MCP-Guide.md](MCP-Guide.md) — connecting `fulgur mcp` to OpenCode, Antigravity, or any stdio MCP client.
- [Skills-Guide.md](Skills-Guide.md) — using and authoring AI agent skills inside `.agents/skills/`.
- [Architecture.md](Architecture.md) — how `cmd/`, `internal/`, and `internal/mcp/` stay single-source-of-truth.
- [Testing-and-CI.md](Testing-and-CI.md) — local checks, unit tests, and GitHub Actions workflows.
