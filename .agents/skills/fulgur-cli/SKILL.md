---
name: fulgur-cli
description: >-
  Operates the Fulgur CLI and MCP server safely to scaffold Opala Consultoria projects,
  MVVM web features, Clean Architecture API modules, sprints, ADRs, case studies, GitHub
  labels, Sprint status reports, and Ametista/secrets policy checks.
---

# Fulgur CLI & MCP Operator

Use this skill whenever interacting with **Opala Consultoria** workspaces via `fulgur` (CLI) or the `fulgur mcp` stdio server.

## Mandatory Pre-Checks

1. Confirm whether you are running inside an `opala-consultoria` workspace (auto-detected by walking up to `projects/_template/`) or pass `--root <path>`.
2. Prefer `--dry-run` (or `dryRun: true` in MCP) before scaffolding projects, features, API modules, or GitHub labels into a new target.
3. Never commit `.env` files, tokens, or client PII generated during demos or tests.

## Tool Mapping (CLI <-> MCP)

| Task | CLI | MCP Tool |
| :--- | :--- | :--- |
| Deep project dossier | `fulgur inspect <slug\|dir>` | `opala_inspect_project` |
| New client project | `fulgur new project --slug <s> --name "<N>"` | `opala_new_project` |
| New MVVM feature | `fulgur new feature --target <dir> --name <kebab>` | `opala_new_feature` |
| New Clean Arch API | `fulgur new api --target <dir> --name <kebab>` | `opala_new_api_module` |
| Next Sprint + Retro | `fulgur new sprint --project <dir> --goal "<g>"` | `opala_new_sprint` |
| Next ADR | `fulgur new adr --project <dir> --title "<t>"` | `opala_new_adr` |
| LGPD case study | `fulgur new case-study --project <dir>` | `opala_new_case_study` |
| Backfill missing specs | `fulgur new specs --project <slug\|dir>` | `opala_bootstrap_specs` |
| Ametista audit | `fulgur check ametista <slug\|dir>` | `opala_check_ametista` |
| Secrets scan | `fulgur check secrets [slug\|path]` | `opala_check_secrets` |
| Project Doctor audit | `fulgur check doctor <slug\|dir>` | `opala_check_doctor` |
| Fleet-wide audit | `fulgur check fleet` | `opala_fleet_audit` |
| Sprint status | `fulgur status [slug\|all]` | `opala_sprint_status` |
| GitHub labels | `fulgur github labels --repo <owner>/<repo>` | `opala_setup_github_labels` |

## Output Rules

- Use `--json` when scripting or parsing CLI results.
- On `fulgur check ametista` failure (`exit 2`), **STOP**, report every failing dependency/import, and follow Opala's Ametista Gap Escalation protocol instead of writing custom UI workarounds.
- On `fulgur check secrets` failure (`exit 2`), **STOP**, alert the user to rotate exposed credentials, and remove them before committing.
