# Fulgur

Named after *Fulgurite* (glass formed when lightning strikes sand), **Fulgur** replaces ad-hoc shell scripts with a single, tested, cross-platform binary designed for both humans and AI agents.

---

## Features

- **Single fast binary**: Go `1.23+` with minimal dependencies (`github.com/spf13/cobra` + standard library).
- **Scaffolding & standardization**: projects, Duo-style MVVM web features (`@opalacorp/ametista`), Clean Architecture API modules, sprints, ADRs, and LGPD-gated case studies.
- **Automated policy gates**: Ametista-only `web/` compliance (`fulgur check ametista`) and secrets/env scanning (`fulgur check secrets`).
- **Built-in MCP server (`fulgur mcp`)**: stdio JSON-RPC 2.0 server exposing all 10 operations as MCP tools with zero extra runtime.
- **Agent-ready workspace**: includes `.mcp.json`, `opencode.json`, `AGENTS.md`, and `.agents/skills/` (`fulgur-cli`, `fulgur-dev`).
- **Docs & CI included**: JetBrains Writerside docs/guides under `spec/docs/Writerside/` and GitHub Actions workflows for Go checks and docs deployment.

---

## Installation

### One-line install (Linux / macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/mrpunkdasilva/fulgur/main/install.sh | sh
```

The installer automatically:
- Downloads the prebuilt binary from the latest GitHub Release (or falls back to `go install github.com/mrpunkdasilva/fulgur@latest` if Go is installed).
- Places/symlinks `fulgur` in `~/.local/bin/fulgur` (override with `FULGUR_INSTALL_DIR`).
- Adds `~/.local/bin` to `~/.zshrc` / `~/.bashrc` when missing.

### From source

```bash
git clone git@github.com:mrpunkdasilva/fulgur.git
cd fulgur
make pr-check   # runs go vet, go test, and go build
make install    # installs fulgur into $(go env GOPATH)/bin
```

Ensure `$(go env GOPATH)/bin` (or `~/.local/bin`) is on your `PATH`.

---

## CLI Commands

Global flags: `--root <path>` (overrides automatic `opala-consultoria` root discovery) and `--json` (machine-readable output).

| Task | Command | MCP Tool |
| :--- | :--- | :--- |
| Scaffold client project | `fulgur new project --slug <slug> --name "<Name>"` | `opala_new_project` |
| Scaffold MVVM web feature | `fulgur new feature --target <dir> --name <kebab>` | `opala_new_feature` |
| Scaffold Clean Arch API module | `fulgur new api --target <dir> --name <kebab>` | `opala_new_api_module` |
| Create next Sprint & Retro | `fulgur new sprint --project <dir> --goal "<goal>"` | `opala_new_sprint` |
| Create next numbered ADR | `fulgur new adr --project <dir> --title "<Title>"` | `opala_new_adr` |
| Create LGPD case study draft | `fulgur new case-study --project <dir>` | `opala_new_case_study` |
| Audit Ametista-only `web/` | `fulgur check ametista <web-dir>` | `opala_check_ametista` |
| Scan for `.env` leaks & tokens | `fulgur check secrets [path]` | `opala_check_secrets` |
| Show Sprint status & blockers | `fulgur status [slug\|path\|all]` | `opala_sprint_status` |
| Apply 34 standard GitHub labels | `fulgur github labels --repo <owner>/<repo>` | `opala_setup_github_labels` |
| Start stdio MCP server | `fulgur mcp` | *(server mode)* |

---

## MCP & Agent Setup

Fulgur ships ready-to-use MCP configs in both [`.mcp.json`](.mcp.json) and [`opencode.json`](opencode.json):

```json
{
  "mcpServers": {
    "fulgur": {
      "command": "fulgur",
      "args": ["mcp"]
    }
  }
}
```

Included agent skills:
- [`.agents/skills/fulgur-cli/SKILL.md`](.agents/skills/fulgur-cli/SKILL.md) — safely operating Fulgur CLI and MCP tools.
- [`.agents/skills/fulgur-dev/SKILL.md`](.agents/skills/fulgur-dev/SKILL.md) — extending Fulgur with new commands, MCP tools, and tests.

---

## Documentation & Guides

Full guides and engineering standards live in [`spec/docs/Writerside/`](spec/docs/Writerside/ds.tree):
- [`Introduction.md`](spec/docs/Writerside/topics/Introduction.md)
- [`CLI-Guide.md`](spec/docs/Writerside/topics/guides/CLI-Guide.md)
- [`MCP-Guide.md`](spec/docs/Writerside/topics/guides/MCP-Guide.md)
- [`Skills-Guide.md`](spec/docs/Writerside/topics/guides/Skills-Guide.md)
- [`Architecture.md`](spec/docs/Writerside/topics/guides/Architecture.md)
- [`Testing-and-CI.md`](spec/docs/Writerside/topics/guides/Testing-and-CI.md)

---

## Development

```bash
make vet       # go vet ./...
make test      # go test -v ./...
make build     # compile bin/fulgur
make pr-check  # vet + test + build
```

See [`AGENTS.md`](AGENTS.md) and [`Contributing-Guide.md`](spec/docs/Writerside/topics/standards/Contributing-Guide.md) for conventions and PR guidelines.
