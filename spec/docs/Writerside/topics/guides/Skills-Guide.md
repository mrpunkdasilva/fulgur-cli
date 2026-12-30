# Skills Guide

Fulgur includes agent skills inside `.agents/skills/` so AI coding assistants understand both how to **use** Fulgur and how to **extend** it safely.

## 1. Included Skills

| Skill | Path | When to Use |
| :--- | :--- | :--- |
| **`fulgur-cli`** | `.agents/skills/fulgur-cli/SKILL.md` | Operating `fulgur` commands or MCP tools (`opala_*`) safely inside Opala workspaces. |
| **`fulgur-dev`** | `.agents/skills/fulgur-dev/SKILL.md` | Adding new Go packages, Cobra commands, MCP tools, unit tests, and docs to Fulgur. |

## 2. How to Add a New Skill

1. Create a folder under `.agents/skills/<skill-name>/`.
2. Add `SKILL.md` with YAML frontmatter:

```markdown
---
name: my-new-skill
description: >-
  Concise description telling agents exactly when to trigger this skill.
---

# Skill Title

Short operational rules, exact commands/tools, and hard boundaries.
```

3. Keep each skill focused on one workflow, reference real commands/flags, and avoid duplicating large docs.
4. Update this table in `Skills-Guide.md` and `AGENTS.md` in the same PR.
