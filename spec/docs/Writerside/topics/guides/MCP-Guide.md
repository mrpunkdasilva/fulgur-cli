# MCP Guide

**Lady Fulgur** (`fulgur`) ships her built-in **Model Context Protocol (MCP)** server over `stdio` (`JSON-RPC 2.0`), requiring zero extra runtime or network ports.

## 1. Starting the Server

```bash
fulgur mcp
# or specifying the workspace root explicitly:
fulgur mcp --root /path/to/opala-consultoria
```

Supported MCP methods: `initialize` (protocol `2024-11-05`), `notifications/initialized`, `ping`, `tools/list`, and `tools/call`.

## 2. Client Configuration

### OpenCode (`opencode.json`)

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "fulgur": {
      "type": "local",
      "command": ["fulgur", "mcp", "--root", "."],
      "enabled": true
    }
  }
}
```

### Generic MCP Config (`.mcp.json`)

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

## 3. Exposed Tools (15)

| Tool Name | Purpose | Required Args |
| :--- | :--- | :--- |
| `opala_squads` | Return the 5 named squads (games/movies/cartoons) & 16 fantasy/sci-fi agents | — |
| `opala_sprint_status` | Report fronts, stories, blockers, and Sprint tasks | *(optional `target`)* |
| `opala_inspect_project` | Deep stack, Ametista version, Git state, ADRs & spec radar | `project` |
| `opala_check_ametista` | Smart `@opalacorp/ametista` compliance gate (`web/` or core lib) | `webDir` |
| `opala_check_secrets` | Scan for `.env` leaks & hardcoded tokens | *(optional `target`)* |
| `opala_check_doctor` | Audit specs, `[to confirm]`, Writerside XML/TOC & Git health | `project` |
| `opala_fleet_audit` | Multi-gate audit across all active projects under `projects/` | — |
| `opala_new_project` | Scaffold client project from `project-spine` | `slug`, `name` |
| `opala_new_feature` | Scaffold Ametista-only MVVM feature | `target`, `name` |
| `opala_new_api_module` | Scaffold Clean Architecture API module | `target`, `name` |
| `opala_new_sprint` | Create next `sprint-XX.md` & `retro-XX.md` | `project` |
| `opala_new_adr` | Create next `adr-XXX-<slug>.md` | `project`, `title` |
| `opala_new_case_study` | Create LGPD-gated case study draft | `project` |
| `opala_bootstrap_specs` | Non-destructively backfill missing `AGENTS.md`, `Makefile` & `spec/**` | `project` |
| `opala_setup_github_labels` | Apply 39 standard GitHub labels (roles + squads) via `gh` | `repo` |
