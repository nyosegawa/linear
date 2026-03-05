# linear CLI — Agent Reference

Use the `linear` CLI to manage Linear issues from the terminal.
All commands exit 0 on success, 1 on failure. Errors are written to stderr in structured format.

## Setup

```bash
export LINEAR_API_KEY=lin_api_xxxx   # https://linear.app/settings/api
linear init                          # run once per repository
```

`linear init` links the repo to a Linear team and sets language preference.
Configuration is saved to `.linear` at the repository root.

## Commands

### list

```
linear list [status]
```

List issues assigned to you.

```bash
linear list            # all statuses, grouped
linear list todo       # unstarted only
linear list doing      # in progress only
linear list done       # completed
```

### get

```
linear get <id>
```

Show full issue detail. `<id>` can be `ABC-123` or just `123` (team prefix auto-completed).

```bash
linear get ABC-123
linear get 123
```

### create

```
linear create "<title>" "<description>"
```

Create a new issue. **Description is required and must be at least 500 characters.**
Write detailed context: background, acceptance criteria, steps to reproduce, expected behavior.

```bash
linear create \
  "Fix null pointer in login flow" \
  "## Background
Users on iOS 17+ report a crash when logging in with Google OAuth...
(continue with full context, acceptance criteria, steps to reproduce)"
```

After creation, the CLI prints a reminder:
```
💬 Reminder: descriptions and comments should be written in Japanese and formatted in Markdown.
```
Verify language and Markdown formatting before proceeding.

### update

```
linear update <id> <status> "<comment>"
```

Update issue status. **Comment is required** — explain what changed and why.

```bash
linear update ABC-123 doing "Starting implementation, created feature branch fix/login-null-ptr"
linear update ABC-123 done  "Deployed to production. Verified on staging with iOS 17 device."
```

Status aliases:

| Input                             | Linear state  |
|-----------------------------------|---------------|
| `todo`, `backlog`                 | unstarted     |
| `doing`, `started`, `in-progress` | started       |
| `done`, `completed`               | completed     |
| `cancelled`                       | cancelled     |

If the team has no matching workflow state, one is created automatically.

After update, the CLI prints a reminder about language and Markdown formatting.

### edit

```
linear edit <id> "<title>" ["<description>"]
```

Update the title and/or description of an existing issue.
Description, when provided, must be at least 500 characters.

```bash
linear edit ABC-123 "Improved title after investigation"
linear edit ABC-123 "Updated title" "Revised description with new findings..."
```

After edit, the CLI prints a reminder about language and Markdown formatting.

### init

```
linear init
```

Interactive setup: select team and language preference.
Re-run to change settings. Updates `.linear` at the repository root.

## Error format

```
ERROR[CODE] message
  hint: what to do next
  context: key=value
```

Error codes:
- `AUTH_MISSING` — `LINEAR_API_KEY` not set
- `AUTH_INVALID` — API key rejected by Linear
- `NOT_FOUND` — issue not found
- `INVALID_INPUT` — bad arguments (missing comment, short description, unknown status)
- `NETWORK_FAILED` — cannot reach Linear API
- `API_ERROR` — Linear returned an error
- `NO_GIT_REPO` — not in a git repo and team is ambiguous
- `TEAM_AMBIGUOUS` — multiple teams, cannot auto-match; run `linear init`
- `TEAM_NOT_FOUND` — no teams in workspace
- `STATE_NOT_FOUND` — unknown state type

## Workflow guidance

```
linear create "..." "..."   → created
linear update <id> doing "Starting work on <summary>"
  ... implement ...
linear update <id> done  "Completed: <what was done and how to verify>"
```

Always provide meaningful comments — they serve as an audit trail in Linear.
