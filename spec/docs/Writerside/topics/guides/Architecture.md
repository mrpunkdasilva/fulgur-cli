# Architecture

Fulgur follows a single-source-of-truth design so CLI commands and MCP tools never drift apart.

## Layout

```text
fulgur/
├── main.go                    # Entrypoint calling cmd.Execute()
├── cmd/                       # Cobra CLI commands (flags, --json, stdout/exit codes)
│   ├── root.go
│   ├── new.go
│   ├── check.go
│   ├── status.go
│   ├── github.go
│   └── mcp.go
├── internal/                  # Pure Go core packages
│   ├── workspace/             # Root discovery, kebab/Pascal/slug utilities
│   ├── checks/                # Ametista-only & secrets scanners
│   ├── scaffold/              # Project, feature, API, sprint, ADR, case-study generators
│   ├── status/                # Sprint & backlog status collector
│   ├── ghlabels/              # Standard GitHub labels via gh CLI
│   └── mcp/                   # Stdio JSON-RPC 2.0 MCP server
├── .agents/skills/            # Fulgur operator & maintainer skills
├── .mcp.json & opencode.json  # Local MCP server registration
└── spec/docs/Writerside/      # Documentation & guides
```

## Design Rules

1. **Pure `internal/` layer**: business logic returns typed structs and `error` values — never prints to stdout or calls `os.Exit`.
2. **Thin adapters**: `cmd/` handles CLI parsing/printing; `internal/mcp/` handles JSON-RPC schemas and tool dispatch.
3. **Minimal dependencies**: only `github.com/spf13/cobra` outside the Go standard library.
