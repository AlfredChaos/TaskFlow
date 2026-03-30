---
name: taskflow
description: Manage projects and issues via TaskFlow CLI — a local terminal-native project management tool
trigger: When user mentions tasks, issues, projects, kanban, progress tracking, sprint planning, task management, backlog, todo
---

# TaskFlow — Task Management Skill

You have access to `taskflow`, a local CLI project management tool (CLI Linear clone).

## Capabilities

- Create, list, update, delete **Projects**
- Create, list, update, move, delete **Issues** (with sub-issues via `--parent`)
- Manage **Labels**, **Comments**, and **Relations** between issues
- Track issue status: `backlog → todo → in_progress → done` (or `canceled`)
- Three-layer hierarchy: Project → Issue → Sub-issue

## Rules

1. Always use `--json` flag for parsing output
2. Status transitions follow a state machine — use `taskflow issue move` (not `update --status`)
3. Issue IDs use `TF-N` format (e.g., `TF-42`)
4. `--assignee me` resolves to `$TASKFLOW_USER` or system username
5. Confirm before deleting
6. Creating an issue requires `--project` and `--title`

## State Machine

Valid transitions:
- `backlog → todo → in_progress → done` (forward)
- `in_progress → todo` (return)
- `done → todo` (reopen)
- Any → `canceled`
- `canceled → backlog` (restore)

Invalid: no skip-forward (e.g., `backlog → done` is rejected)

## Quick Reference

```bash
# Projects
taskflow project list --json
taskflow project create --name "Name" [--desc "Desc"] --json
taskflow project show <id|name> --json
taskflow project update <id> [--name X] [--desc X] [--status archived] --json
taskflow project delete <id>

# Issues
taskflow issue list [--project <name>] [--status todo] [--assignee me] [--priority high] [--label bug] --json
taskflow issue create --project <name> --title "Title" [--priority high] [--assignee me] [--due 2026-04-01] [--estimate 4] [--parent TF-1] --json
taskflow issue show <TF-N> --json
taskflow issue update <TF-N> [--title X] [--desc X] [--priority X] [--assignee X] [--due X] [--estimate N] --json
taskflow issue move <TF-N> --status <target> --json
taskflow issue delete <TF-N>

# Comments
taskflow comment add --issue <TF-N> --body "text" [--author me] --json
taskflow comment list --issue <TF-N> --json

# Labels
taskflow label create --name "bug" [--color "#ff0000"] --json
taskflow label list --json
taskflow label add --issue <TF-N> --name "bug"
taskflow label remove --issue <TF-N> --name "bug"

# Relations
taskflow relation add --source <TF-N> --target <TF-N> --type <blocks|related|duplicate> --json
taskflow relation list --issue <TF-N> --json
taskflow relation remove <relation-id>
```

## Output Formats

- `--json`: JSON output (recommended for Agent parsing)
- `--quiet`: Only output IDs (one per line, for piping)
- Default: formatted terminal table

## Priority Values

`urgent` (1) > `high` (2) > `normal` (3, default) > `low` (4) > `none` (0)

See [commands.md](commands.md) for full parameter reference and [workflows.md](workflows.md) for common patterns.
