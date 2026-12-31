# Graph Report - fulgur  (2026-12-31)

## Corpus Check
- 50 files · ~236,495 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 11 file(s) not represented in the graph (top: .xml 3, (none) 2, .list 2)

## Summary
- 378 nodes · 942 edges · 31 communities (28 shown, 3 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 74 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `af57ea07`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/tui.go
- Model
- doctor.go
- scaffold.go
- init
- server.go
- inspector.go
- 3. Command Reference
- README.md
- main
- fulgur
- MCP Guide
- Security & LGPD Guidelines
- user-story.md
- PULL_REQUEST_TEMPLATE.md
- status/status.go
- Contributing Guide
- Pull Request & Code Review Guidelines
- Fulgur — Repository & AI Agent Rules
- Fulgur CLI & MCP Operator
- Fulgur Maintainer & Developer
- bug-report.md
- Installation
- Testing & CI
- Git Branching Strategy & Commit Rules
- task.md
- Architecture
- Skills Guide
- fulgur
- github.com/mrpunkdasilva/fulgur-cli

## God Nodes (most connected - your core abstractions)
1. `Model` - 40 edges
2. `maxInt()` - 19 edges
3. `init()` - 14 edges
4. `Report` - 14 edges
5. `InspectProject()` - 14 edges
6. `init()` - 12 edges
7. `CheckAmetista()` - 11 edges
8. `CheckSecrets()` - 11 edges
9. `truncate()` - 11 edges
10. `CheckProjectDoctor()` - 10 edges

## Surprising Connections (you probably didn't know these)
- `init()` --calls--> `failCmd()`  [INFERRED]
  projects/fulgur/cmd/check.go → projects/fulgur/cmd/root.go
- `init()` --calls--> `printJSON()`  [INFERRED]
  projects/fulgur/cmd/check.go → projects/fulgur/cmd/root.go
- `init()` --calls--> `resolveRoot()`  [INFERRED]
  projects/fulgur/cmd/check.go → projects/fulgur/cmd/root.go
- `printReport()` --calls--> `printJSON()`  [INFERRED]
  projects/fulgur/cmd/check.go → projects/fulgur/cmd/root.go
- `TestCheckAmetistaDetectsCompetingUIAndRawDiv()` --calls--> `CheckAmetista()`  [INFERRED]
  projects/fulgur/internal/checks/checks_test.go → projects/fulgur/internal/checks/checks.go

## Import Cycles
- None detected.

## Communities (31 total, 3 thin omitted)

### Community 0 - "ui/tui.go"
Cohesion: 0.10
Nodes (41): Execute(), init(), go_pkg_bytes, go_pkg_encoding_json, go_pkg_fmt, go_pkg_github_com_charmbracelet_bubbletea, go_pkg_github_com_charmbracelet_lipgloss, go_pkg_github_com_charmbracelet_x_ansi (+33 more)

### Community 1 - "Model"
Cohesion: 0.13
Nodes (20): github.com/charmbracelet/bubbletea.Cmd, github.com/charmbracelet/bubbletea.KeyMsg, github.com/charmbracelet/bubbletea.Model, github.com/charmbracelet/bubbletea.MouseMsg, github.com/charmbracelet/bubbletea.Msg, RenderFulgurBust(), FormatCheckLines(), ShortenPath() (+12 more)

### Community 2 - "doctor.go"
Cohesion: 0.12
Nodes (25): Finding, init(), printReport(), go_pkg_encoding_xml, go_pkg_io_fs, CheckAmetista(), CheckSecrets(), Report (+17 more)

### Community 3 - "scaffold.go"
Cohesion: 0.10
Nodes (34): go_pkg_errors, go_pkg_regexp, go_pkg_strconv, go_pkg_unicode, regexp.Regexp, BootstrapSpecs(), apiLabel(), copyDir() (+26 more)

### Community 4 - "init"
Cohesion: 0.14
Nodes (24): resolveProjectOrPath(), init(), init(), init(), init(), failCmd(), printJSON(), resolveRoot() (+16 more)

### Community 5 - "server.go"
Cohesion: 0.15
Nodes (18): Label, go_pkg_bufio, go_pkg_io, go_pkg_os_exec, encoding/json.RawMessage, io.Reader, io.Writer, Apply() (+10 more)

### Community 6 - "inspector.go"
Cohesion: 0.28
Nodes (12): AppendBacklogStory(), BacklogStory, ProjectDossier, SprintTask, InspectAmetistaCore(), InspectProject(), isDir(), isFile() (+4 more)

### Community 7 - "3. Command Reference"
Cohesion: 0.15
Nodes (12): 1. Installation, 2. Interactive Steampunk TUI (`fulgur` / `fulgur tui`), 3. Command Reference, CLI Guide, GitHub Helpers, Global Flags, Inspection & Status, Linux & macOS (one-line installer) (+4 more)

### Community 8 - "README.md"
Cohesion: 0.22
Nodes (7): CLI Commands & MCP Tools, Development, Documentation & Guides, Features, MCP & Agent Setup, Fulgur Documentation, Guides

### Community 9 - "main"
Cohesion: 0.46
Nodes (7): detect_arch(), detect_os(), ensure_path_entry(), install_from_go(), install_from_release(), main(), install.sh script

### Community 10 - "fulgur"
Cohesion: 0.25
Nodes (7): command, enabled, type, instructions, mcp, fulgur, $schema

### Community 11 - "MCP Guide"
Cohesion: 0.29
Nodes (6): 1. Starting the Server, 2. Client Configuration, 3. Exposed Tools (14), Generic MCP Config (`.mcp.json`), MCP Guide, OpenCode (`opencode.json`)

### Community 12 - "Security & LGPD Guidelines"
Cohesion: 0.29
Nodes (6): 1. Secrets Hygiene, 2. Authentication & Authorization, 3. Input Validation & Output Safety, 4. LGPD & Data Minimization, 5. Pre-Release Security Checklist, Security & LGPD Guidelines

### Community 13 - "user-story.md"
Cohesion: 0.33
Nodes (5): Acceptance Criteria, Definition of Ready (PO Gate), Non-Functional Requirements (`NF-XX`), Out of Scope (Park in Upsell Queue), Story

### Community 14 - "PULL_REQUEST_TEMPLATE.md"
Cohesion: 0.33
Nodes (5): Change Details, Evidence (Commands / Test Output), Growth / Upsell Note (Optional), Mandatory Gates, Summary

### Community 15 - "status/status.go"
Cohesion: 0.60
Nodes (5): go_pkg_sort, Collect(), dirExists(), ProjectStatus, inspectProject()

### Community 16 - "Contributing Guide"
Cohesion: 0.33
Nodes (5): 1. Before You Start, 2. Branch & Commit Workflow, 3. Pre-PR Verification, 4. Pull Request & Review, Contributing Guide

### Community 17 - "Pull Request & Code Review Guidelines"
Cohesion: 0.33
Nodes (5): 1. Opening a Pull Request (Author Checklist), 2. Code Review Focus Areas (Architect Gate), 3. Severity Tags for Review Comments, 4. Submitting Reviews via `gh` CLI, Pull Request & Code Review Guidelines

### Community 18 - "Fulgur — Repository & AI Agent Rules"
Cohesion: 0.40
Nodes (4): 1. Stack & Layout, 2. Quick Commands, 3. Non-Negotiable Engineering Rules, Fulgur — Repository & AI Agent Rules

### Community 19 - "Fulgur CLI & MCP Operator"
Cohesion: 0.40
Nodes (4): Fulgur CLI & MCP Operator, Mandatory Pre-Checks, Output Rules, Tool Mapping (CLI <-> MCP)

### Community 20 - "Fulgur Maintainer & Developer"
Cohesion: 0.40
Nodes (4): Architecture Contract, Checklist for Adding a New Capability, Fulgur Maintainer & Developer, Rules

### Community 21 - "bug-report.md"
Cohesion: 0.40
Nodes (4): Actual Result, Evidence, Expected Result, Steps to Reproduce

### Community 22 - "Installation"
Cohesion: 0.40
Nodes (5): From source, Installation, Linux & macOS (one-line installer), Via Go (any OS: Linux, macOS, Windows), Windows (PowerShell)

### Community 23 - "Testing & CI"
Cohesion: 0.40
Nodes (4): 1. Local Verification, 2. CI Workflows (`.github/workflows/`), 3. Writing Tests, Testing & CI

### Community 24 - "Git Branching Strategy & Commit Rules"
Cohesion: 0.40
Nodes (4): 1. Branch Naming, 2. Commit Messages (Conventional Commits in English), 3. End-to-End Board Flow, Git Branching Strategy & Commit Rules

### Community 25 - "task.md"
Cohesion: 0.50
Nodes (3): Parent Story, Scope, Verification & Handoff

### Community 26 - "Architecture"
Cohesion: 0.50
Nodes (3): Architecture, Design Rules, Layout

### Community 27 - "Skills Guide"
Cohesion: 0.50
Nodes (3): 1. Included Skills, 2. How to Add a New Skill, Skills Guide

## Knowledge Gaps
- **79 isolated node(s):** `fulgur`, `github.com/mrpunkdasilva/fulgur-cli`, `auditResultMsg`, `$schema`, `instructions` (+74 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 99 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Model` connect `Model` to `ui/tui.go`, `doctor.go`, `inspector.go`, `status/status.go`?**
  _High betweenness centrality (0.059) - this node is a cross-community bridge._
- **Why does `InspectProject()` connect `inspector.go` to `doctor.go`, `init`, `server.go`?**
  _High betweenness centrality (0.012) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `maxInt()` (e.g. with `FormatCheckLines()` and `FormatFleetLines()`) actually correct?**
  _`maxInt()` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `fulgur`, `github.com/mrpunkdasilva/fulgur-cli`, `auditResultMsg` to the rest of the system?**
  _79 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/tui.go` be split into smaller, more focused modules?**
  _Cohesion score 0.09726775956284153 - nodes in this community are weakly interconnected._
- **Should `Model` be split into smaller, more focused modules?**
  _Cohesion score 0.12727272727272726 - nodes in this community are weakly interconnected._
- **Should `doctor.go` be split into smaller, more focused modules?**
  _Cohesion score 0.12012012012012012 - nodes in this community are weakly interconnected._