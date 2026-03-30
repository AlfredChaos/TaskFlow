# TaskFlow CLI Command Reference

## Global Flags

| Flag | Description |
|---|---|
| `--json` | Output JSON (recommended for Agent) |
| `--quiet` | Output only IDs (one per line) |
| `--db <path>` | Override database path (default: `~/.taskflow/taskflow.db`) |

## Environment Variables

| Variable | Description |
|---|---|
| `TASKFLOW_DB_PATH` | Override default database path |
| `TASKFLOW_USER` | Override "me" resolution for `--assignee me` |

---

## Project Commands

### `taskflow project list [--status active|archived] --json`

```json
[
  {
    "id": "59f610c1-63b1-4891-a3d6-2954ddb1f918",
    "name": "Sprint 1",
    "description": "First sprint",
    "status": "active",
    "created_at": "2026-03-29T10:00:00+08:00",
    "updated_at": "2026-03-29T10:00:00+08:00"
  }
]
```

### `taskflow project create --name "Name" [--desc "Desc"] --json`

Required: `--name`. Returns the created project object.

### `taskflow project show <id|name> --json`

Accepts UUID or project name. Returns a single project object.

### `taskflow project update <id> [--name X] [--desc X] [--status archived] --json`

Returns the updated project object. Only specified fields are changed.

### `taskflow project delete <id>`

Returns: `Project <id> deleted`

---

## Issue Commands

### `taskflow issue list [filters...] --json`

Filters (all optional, combinable):
- `--project <id|name>` — filter by project
- `--status <status>` — filter by status
- `--assignee <name|me>` — filter by assignee
- `--priority <urgent|high|normal|low>` — filter by priority
- `--label <name>` — filter by label

```json
[
  {
    "id": "c9e8f313-ce6b-4056-bf4c-f1305bdd51e7",
    "seq_num": 1,
    "project_id": "59f610c1-...",
    "title": "Fix login",
    "description": "",
    "status": "todo",
    "priority": 2,
    "assignee": "alice",
    "due_date": "2026-04-01T00:00:00Z",
    "estimate": 4,
    "created_at": "2026-03-29T10:00:00+08:00",
    "updated_at": "2026-03-29T10:00:00+08:00"
  }
]
```

### `taskflow issue create --project <id|name> --title "Title" [options] --json`

Required: `--project`, `--title`

Optional:
- `--desc "description"` — Markdown description
- `--priority <urgent|high|normal|low>` — default: normal
- `--assignee <name|me>` — "me" resolves to $TASKFLOW_USER or $USER
- `--parent <TF-N|uuid>` — create as sub-issue
- `--due <YYYY-MM-DD>` — due date
- `--estimate <hours>` — estimated hours

### `taskflow issue show <TF-N|uuid> --json`

Accepts short ID (TF-42) or UUID. Returns full issue object.

### `taskflow issue update <TF-N> [field flags] --json`

Updates non-status fields. Does NOT change status — use `move` for that.

Flags: `--title`, `--desc`, `--priority`, `--assignee`, `--due`, `--estimate`

### `taskflow issue move <TF-N> --status <target> --json`

State machine enforced transitions. Returns updated issue on success.

Error on invalid transition:
```
Error: invalid transition: backlog -> done (valid targets: [todo canceled])
```

### `taskflow issue delete <TF-N>`

Returns: `Issue TF-N deleted`

---

## Comment Commands

### `taskflow comment add --issue <TF-N> --body "text" [--author me] --json`

Required: `--issue`, `--body`. Author defaults to "me".

### `taskflow comment list --issue <TF-N> --json`

Returns array of comments ordered by creation time (oldest first).

---

## Label Commands

### `taskflow label create --name "bug" [--color "#ff0000"] --json`

Required: `--name`. Color is optional hex string.

### `taskflow label list --json`

Returns all labels ordered by name.

### `taskflow label add --issue <TF-N> --name "bug"`

Add existing label to issue. Label must be created first.

### `taskflow label remove --issue <TF-N> --name "bug"`

Remove label from issue.

---

## Relation Commands

### `taskflow relation add --source <TF-N> --target <TF-N> --type <type> --json`

Types: `blocks`, `related`, `duplicate`

### `taskflow relation list --issue <TF-N> --json`

Lists all relations where issue is source OR target.

### `taskflow relation remove <relation-id>`

Remove by relation UUID.
