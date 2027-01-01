<p align="center">
  <img src="fulgur.png" alt="Lady Fulgur — Storm-Glass Artificer" width="420">
</p>

<h1 align="center">Fulgur</h1>

<p align="center">
  <strong>Steampunk Dark Fantasy CLI, interactive TUI, and built-in stdio MCP server for multi-project scaffolding, audits, and sprint workflows.</strong>
</p>

Named after *Fulgurite* (glass formed when lightning strikes sand), **Lady Fulgur** replaces ad-hoc shell scripts with a single, tested, cross-platform binary designed for both humans and AI agents. She orchestrates scaffolding, policy gates, squad workspaces, and sprint workflows from one place.

---

## Features

- **Lady Fulgur Steampunk Dark Fantasy TUI (`fulgur` / `fulgur tui`)**: burnt brownish-orange copper aesthetics, animated ASCII portrait (compact bust on short VS Code terminals), spinning brass gears, crackling lightning sparks, height-clamped scrollable panels, mouse-wheel support, and 6 interactive decks:
  1. **`[1] Aether Deck`**: live project filter (`/`), boiler gauges, and real-time **Alchemical Dossier** (detected stack, Ametista version, Git state, spec radar, `[to confirm]` count).
  2. **`[2] Storm-Glass Lens`**: 5 inspection gates (`[a]` smart Ametista check, `[s]` project secrets, `[d]` Project Doctor, `[b]` Fleet Matrix, `[w]` workspace secrets) with scrollable reports and `←`/`→` pane focus.
  3. **`[3] Clockwork Forge`**: interactive wizard for all 7 blueprints (auto-filled with the active project, `Ctrl+P` to cycle realms, `Phantom Dry-Run` valve).
  4. **`[4] Scrum Chronicle`**: inspect `backlog.md` (`US-XX`), toggle `sprint-XX.md` checkboxes (`Space`) directly on disk, add stories (`n`), or create the next Sprint (`+`).
  5. **`[5] Conduit & Codex`**: live list of all **15 stdio MCP tools**, 39 GitHub labels preview (`g`), and master `project-spine` health check (`v`).
  6. **`[6] Agent Deck`**: live roster across the 5 named squads (games/movies/cartoons) and fantasy/sci-fi book lead agents, task dispatch, and activity feed.
- **Dedicated Squad Workspace TUI (`fulgur workspace`)**: interactive top bar with **Project Switcher** (`/`/`Ctrl+P` + mouse clicks) and **Territory Drill-Down** across *Thoryn*, *Velyr*, *Sylmar*, *Noryn*, *Vyrgard* (Platform/DX + Explorer), *Eldyr* (Cross Architects N2), *Myrhold* (Security Champion), *Lyrven* (Copy/Docs), and *Kyran* (Manager), gravatar roster, returns, backlog, DM/`#geral` chat, and live `agy` execution.
- **Single fast binary**: Go `1.23+` (`spf13/cobra`, `charmbracelet/bubbletea`, `charmbracelet/lipgloss`).
- **Built-in MCP server (`fulgur mcp`)**: stdio JSON-RPC 2.0 server exposing all **15 operations** (`opala_*`) with zero extra runtime. She keeps CLI, TUI, and MCP aligned on a single source of truth.
- **Agent-ready workspace**: includes `.mcp.json`, `opencode.json`, `AGENTS.md`, and `.agents/skills/` (`fulgur-cli`, `fulgur-dev`).

---

## Installation

### Linux & macOS (one-line installer)

```bash
curl -fsSL https://raw.githubusercontent.com/mrpunkdasilva/fulgur-cli/main/install.sh | sh
```

The installer automatically:
- Downloads the prebuilt binary (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`) from the latest GitHub Release — or falls back to `go install github.com/mrpunkdasilva/fulgur-cli@latest` if Go is installed.
- Places/symlinks `fulgur` in `~/.local/bin/fulgur` (override with `FULGUR_INSTALL_DIR`).
- Adds `~/.local/bin` to `~/.zshrc` / `~/.bashrc` when missing.

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/mrpunkdasilva/fulgur-cli/main/install.ps1 | iex
```

The PowerShell installer:
- Downloads `fulgur_windows_amd64.zip` or `fulgur_windows_arm64.zip` from the latest GitHub Release (or falls back to `go install`).
- Installs `fulgur.exe` to `%LOCALAPPDATA%\Programs\fulgur` (override with `$env:FULGUR_INSTALL_DIR`) and adds it to your User `PATH`.

### Via Go (any OS: Linux, macOS, Windows)

Requires Go `1.23+`:

```bash
go install github.com/mrpunkdasilva/fulgur-cli@latest
```

### From source

```bash
git clone git@github.com:mrpunkdasilva/fulgur-cli.git
cd fulgur
make pr-check   # runs go vet, go test, and go build
make install    # installs fulgur into $(go env GOPATH)/bin
```

Ensure `~/.local/bin` or `$(go env GOPATH)/bin` is on your `PATH`.

---

## CLI Commands & MCP Tools

Global flags: `--root <path>` (overrides automatic `opala-consultoria` root discovery), `--json` (pure JSON output), `--no-anim` (disables terminal animations), and `--version`.

| Task | Command | MCP Tool (`fulgur mcp`) |
| :--- | :--- | :--- |
| Launch 6-tab Steampunk TUI | `fulgur` or `fulgur tui` | *(interactive TUI)* |
| Launch interactive Squad Workspace TUI | `fulgur workspace [--project <slug>]` | *(workspace TUI)* |
| List 5 named squads & fantasy/sci-fi agents | `fulgur agents squads` | `opala_squads` |
| Display animated Lady Fulgur crest | `fulgur banner` | *(visual banner)* |
| Deep project stack, Git & spec dossier | `fulgur inspect <slug\|dir>` | `opala_inspect_project` |
| Show Sprint gauges & blockers | `fulgur status [slug\|path\|all]` | `opala_sprint_status` |
| Audit Ametista-only (smart web/core) | `fulgur check ametista <slug\|dir>` | `opala_check_ametista` |
| Scan for `.env` leaks & tokens | `fulgur check secrets [slug\|path]` | `opala_check_secrets` |
| Audit specs, Writerside XML & Git | `fulgur check doctor <slug\|dir>` | `opala_check_doctor` |
| Batch-audit entire project fleet | `fulgur check fleet` | `opala_fleet_audit` |
| Scaffold client project | `fulgur new project --slug <slug> --name "<Name>"` | `opala_new_project` |
| Scaffold MVVM web feature | `fulgur new feature --target <dir> --name <kebab>` | `opala_new_feature` |
| Scaffold Clean Arch API module | `fulgur new api --target <dir> --name <kebab>` | `opala_new_api_module` |
| Create next Sprint & Retro | `fulgur new sprint --project <dir> --goal "<goal>"` | `opala_new_sprint` |
| Create next numbered ADR | `fulgur new adr --project <dir> --title "<Title>"` | `opala_new_adr` |
| Create LGPD case study draft | `fulgur new case-study --project <dir>` | `opala_new_case_study` |
| Backfill missing specs in project | `fulgur new specs --project <slug\|dir>` | `opala_bootstrap_specs` |
| Apply 39 standard GitHub labels (roles + squads) | `fulgur github labels --repo <owner>/<repo>` | `opala_setup_github_labels` |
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
