# Architecture

Fulgur follows a single-source-of-truth design so the CLI, the interactive TUI, and the MCP server never drift apart.

## Layout

```text
fulgur/
├── main.go                    # Entrypoint calling cmd.Execute()
├── cmd/                       # Cobra CLI commands (flags, --json, exit codes)
│   ├── root.go                # Launches TUI on bare TTY `fulgur`, handles --json/--no-anim
│   ├── tui.go                 # `fulgur tui` and `fulgur banner`
│   ├── inspect.go             # `fulgur inspect`
│   ├── new.go                 # `fulgur new {project,feature,api,sprint,adr,case-study,specs}`
│   ├── check.go               # `fulgur check {ametista,secrets,doctor,fleet}`
│   ├── status.go              # `fulgur status`
│   ├── github.go              # `fulgur github labels`
│   └── mcp.go                 # `fulgur mcp`
├── internal/                  # Pure Go core packages
│   ├── workspace/             # Root discovery, kebab/Pascal/slug utilities
│   ├── inspector/             # Stack/manifest detection, Git state, Scrum tasks & backlog
│   ├── checks/                # Ametista, Secrets, Project Doctor & Fleet Audit
│   ├── scaffold/              # Project, feature, API, sprint, ADR, case-study & spec backfill
│   ├── status/                # Sprint & backlog status collector
│   ├── ghlabels/              # Standard 34 GitHub labels via gh CLI
│   ├── mcp/                   # Stdio JSON-RPC 2.0 MCP server (14 tools)
│   └── ui/                    # Steampunk Dark Fantasy theme, ASCII art, CLI & Bubble Tea TUI
├── .agents/skills/            # Fulgur operator & maintainer skills
├── .mcp.json & opencode.json  # Local MCP server registration
└── spec/docs/Writerside/      # Documentation & guides
```

## Design Rules

1. **Pure `internal/` layer**: business logic (`inspector`, `checks`, `scaffold`, `status`, `ghlabels`) returns typed structs and `error` values — never prints to stdout or calls `os.Exit`.
2. **Thin adapters**: `cmd/`, `internal/ui/`, and `internal/mcp/` are thin presentation/transport layers delegating to the same core packages.
3. **Zero ANSI leakage in automation**: `--json`, `--no-anim`, CI/non-TTY pipes, and `fulgur mcp` never emit colors or terminal control sequences.
