# CLI Guide

## 1. Installation

### Linux & macOS (one-line installer)

```bash
curl -fsSL https://raw.githubusercontent.com/mrpunkdasilva/fulgur-cli/main/install.sh | sh
```

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/mrpunkdasilva/fulgur-cli/main/install.ps1 | iex
```

### Via Go or local clone (Linux, macOS, Windows)

Requires Go `1.23+`:

```bash
go install github.com/mrpunkdasilva/fulgur-cli@latest
# or from a local clone:
make install
```

On Linux/macOS, ensure `~/.local/bin` or `$(go env GOPATH)/bin` is on your `PATH`. On Windows, `install.ps1` automatically adds `$env:LOCALAPPDATA\Programs\fulgur` to your User `PATH`.

## 2. Interactive Steampunk TUI (`fulgur` / `fulgur tui`)

Running bare `fulgur` (or `fulgur tui`) in an interactive terminal opens **Lady Fulgur's Steampunk Dark Fantasy Command Deck** with keyboard and mouse-wheel support:

| Tab | Name | What It Does |
| :---: | :--- | :--- |
| `[1]` | **Aether Deck** | Live project filter (`/`), compact/full animated Lady Fulgur portrait, boiler telemetry, and real-time **Alchemical Dossier** (stack, Git state, spec radar, `[to confirm]` count). |
| `[2]` | **Storm-Glass Lens** | Runs 5 live gates (`[a]` smart Ametista, `[s]` project secrets, `[d]` Project Doctor, `[b]` Fleet Matrix, `[w]` workspace secrets) with scrollable reports and `←`/`→` pane focus. |
| `[3]` | **Clockwork Forge** | Interactive wizard for all 7 blueprints (auto-filled with the active project, `Ctrl+P` to switch realms, `Phantom Dry-Run` valve). |
| `[4]` | **Scrum Chronicle** | View `backlog.md` (`US-XX`), toggle `sprint-XX.md` checkboxes (`Space`) directly on disk, add stories (`n`), or create the next Sprint (`+`). |
| `[5]` | **Conduit & Codex** | Inspect all **15 stdio MCP tools**, preview 39 GitHub labels (`g`), or check master `project-spine` health (`v`). |
| `[6]` | **Agent Deck** | Browse the 5 named squads (games/movies/cartoons) & fantasy/sci-fi book agents, dispatch tasks, and follow the live feed. |

Run `fulgur workspace` to launch Lady Fulgur's dedicated Squad Workspace TUI (with top-bar Project Switcher `<`/`>`/`Ctrl+P` and Squad Switcher `[`/`]`/`Ctrl+S`), or `fulgur banner` to display her animated ASCII portrait and wordmark.

### Global Flags

- `--root <path>` — override automatic `opala-consultoria` root detection (walks up to find `project-spine/`).
- `--json` — emit pure JSON for scripts and automation (disables banners, colors, and animations).
- `--no-anim` — disable clockwork terminal animations while keeping copper styling.
- `--version` — print the semantic version.
- `-h, --help` — show Steampunk Dark Fantasy help for any command.

## 3. Command Reference

### Inspection & Status

```bash
fulgur status
fulgur status acme --json
fulgur inspect biotratos
```

### Policy Gates (`fulgur check`)

Exit code `2` indicates policy failures; `0` means no failures (warnings may still be printed).

```bash
fulgur check ametista projects/acme/web   # smart: also accepts project slug or core ametista
fulgur check secrets projects/acme
fulgur check doctor acme
fulgur check fleet
```

### Scaffolding (`fulgur new`)

```bash
fulgur new project --slug acme --name "Acme Clinic" --web next --api next --ticket 3500 --goal "Increase WhatsApp bookings"
fulgur new feature --target "projects/acme/web/src/app/(protected)" --name booking-history
fulgur new api --target projects/acme/web/src/app/api --name booking --mode next
fulgur new sprint --project projects/acme --goal "Ship MVP booking flow" --days 7
fulgur new adr --project projects/acme --title "Use PostgreSQL" --story US-01
fulgur new case-study --project projects/acme
fulgur new specs --project acme --dry-run
```

### Squads & GitHub Helpers

```bash
fulgur agents squads
fulgur github labels --repo opalacorp/acme --dry-run
```
