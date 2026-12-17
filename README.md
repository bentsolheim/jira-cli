# jira-cli

A command-line tool for querying your internal Jira installation, optimized for AI/KI agent consumption.

## Features

- **macOS Keychain integration** — PAT stored securely, no config files
- **JQL search** — Full Jira Query Language support
- **Issue management** — Create, update, link, comment on, and fetch issue details
- **Agent-friendly output** — Markdown (default), JSON, and plain text formats
- **Epic awareness** — "Issues in Epic" links are treated as children alongside subtasks
- **Flattened structure** — Output is deliberately simplified for LLM context windows
- **YAML input** — Create and update issues via structured YAML (ideal for automation)

## Installation

```bash
go install github.com/bentsolheim/jira-cli@latest
```

Or build from source:

```bash
git clone https://github.com/bentsolheim/jira-cli.git
cd jira-cli
go build -o jira-cli .
```

## Setup

### 1. Store your PAT

Generate a Personal Access Token in Jira (Profile → Personal Access Tokens), then:

```bash
jira-cli auth store
```

### 2. Verify authentication

```bash
jira-cli auth test
```

## Usage

### List issues

```bash
# List open issues in your default project (set JIRA_PROJECT env var)
jira-cli ls

# List your assigned issues
jira-cli ls --mine

# Search within summaries/descriptions
jira-cli ls authentication

# Filter by status or project
jira-cli ls --status "In Progress" --project MUP

# Include closed issues
jira-cli ls --include-closed
```

### Create issues

Create issues by providing YAML input via stdin:

```bash
echo 'project: MUP
summary: Fix authentication bug
description: Users cannot log in with SSO
type: Bug
labels:
  - security
  - urgent
epicLink: MUP-123' | jira-cli create --output json
```

**Supported fields:**
- `project` (required) — Project key (e.g., "MUP")
- `summary` (required) — Issue summary
- `type` (required) — Issue type name (e.g., "Task", "Bug", "Story", "Forbedring", "Epos")
- `description` — Issue description (optional)
- `labels` — Array of label strings (optional)
- `epicLink` — Epic issue key to link stories/tasks to (optional)
- `epicName` — Epic short name, required when creating Epos/Epic (optional)
- `parent` — Parent issue key for subtasks only (optional)
- `parentLink` — Parent Link for Epic → Del-leveranse hierarchy (optional)
- `assignee` — Assignee username, e.g. `k77319` (optional)
- `links` — Issue links to create from the new issue, each with `type` and `issue` (optional, see [Link issues](#link-issues))

```yaml
links:
  - type: Relatert
    issue: SILE-6418
```

### Update issues

Update existing issues with YAML input and the `--issue-key` flag:

```bash
echo 'summary: Updated summary
description: New description
labels:
  - updated
  - backend' | jira-cli update --issue-key MUP-123 --output json
```

All fields are optional for updates. Only provided fields will be modified. Set `assignee` to a username to reassign the issue. `links` adds links (existing links are kept); an update with only `links` changes no fields.

### Change status (transitions)

```bash
# List the transitions available for the issue (read-only)
jira-cli transition KIUT-151

# Show which transition would be used, without performing it
jira-cli transition KIUT-151 "I gang" --dry-run

# Perform the transition
jira-cli transition KIUT-151 "I gang" -o json
```

The target matches a transition ID, a transition name or the target status name, case-insensitively. If several transitions lead to the same status, use the ID.

### Link issues

```bash
# List the link types configured in Jira (read-only; names may be localized)
jira-cli link -o json

# Resolve type and direction without creating the link
jira-cli link KIUT-162 SILE-6418 --type Relatert --dry-run

# Create the link
jira-cli link KIUT-162 SILE-6418 --type Relatert -o json
```

`jira-cli link FROM TO --type TYPE` creates a link that reads "FROM <outward description> TO". `--type`/`-t` matches a link type ID, name, outward description or inward description, case-insensitively and in that order. Passing an inward description reverses the stored direction, so `link A-1 B-2 --type "blokkert av"` stores "B-2 blokkerer A-1". The output shows the resulting sentence in `description` (with `from`, `relation`, `to`, `type`).

In issue output, each entry in `links` has a `relation` that reads from the issue being shown, e.g. `"relation": "blokkert av", "issueKey": "B-2"` means "this issue is blocked by B-2".

`create` and `update` accept the same links in YAML under `links:` (`type` + `issue`, reading "<this issue> <type> <issue>"). Link types are validated before anything is changed; links are created after the issue is created or updated.

### Comment on issues

Add a comment to an issue. The body is sent as-is, so write it in Jira wiki markup (`h3.`, `*bold*`, `* bullet`, `{code}…{code}`, `[text|url]`).

```bash
# From a file (recommended for multiline text)
jira-cli comment MUP-123 --file comment.txt --output json

# From stdin (piped, or explicitly with --file -)
cat comment.txt | jira-cli comment MUP-123
jira-cli comment MUP-123 --file - < comment.txt

# Inline text
jira-cli comment MUP-123 --body "Deployed to test."

# Preview without contacting Jira
jira-cli comment MUP-123 --file comment.txt --dry-run
```

The body comes from exactly one of `--file`/`-f`, `--body`/`-b`, or stdin (stdin is used only when neither flag is given). Trailing whitespace is trimmed, and an empty body is rejected. The output includes the comment `id`, `author`, `created`, `body` and a `url` that links directly to the comment.

### Search for issues

```bash
# Default markdown output
jira-cli search "project = MYPROJ AND status = Open"

# JSON output (for programmatic use)
jira-cli search "assignee = currentUser() ORDER BY updated DESC" -o json

# Limit results
jira-cli search "labels = backend" --max-results 10
```

### Get issue details

```bash
# Markdown (default)
jira-cli issue PROJ-123

# JSON
jira-cli issue PROJ-123 -o json

# Plain text
jira-cli issue PROJ-123 -o text
```

### Use with a different Jira instance

```bash
jira-cli --url https://other-jira.example.com search "project = FOO"
```

## Output Formats

| Format | Flag | Best for |
|--------|------|----------|
| Markdown | `-o markdown` | Default. Human-readable, LLM context windows |
| JSON | `-o json` | AI agents, piping to `jq`, programmatic use |
| Text | `-o text` | Human terminal use |

## Example JSON Output

```json
{
  "key": "PROJ-123",
  "summary": "Implement user authentication",
  "status": "In Progress",
  "priority": "High",
  "type": "Story",
  "assignee": "Jane Doe",
  "project": "PROJ",
  "labels": ["backend", "security"],
  "created": "2026-01-15T10:30:00.000+0100",
  "updated": "2026-02-20T14:22:00.000+0100",
  "description": "As a user I want to...",
  "children": [
    {"key": "PROJ-124", "summary": "Add login endpoint", "status": "Done", "type": "Sub-task"},
    {"key": "PROJ-125", "summary": "Add OAuth support", "status": "Open", "type": "Story"}
  ],
  "comments": [
    {
      "author": "John Smith",
      "created": "2026-02-18T09:00:00.000+0100",
      "body": "Ready for review"
    }
  ]
}
```

## Keychain Management

```bash
jira-cli auth store    # Store/update PAT
jira-cli auth test     # Verify PAT works
jira-cli auth delete   # Remove PAT from Keychain
```

The PAT is stored in macOS Keychain under service name `jira-cli` with the Jira URL as the account identifier.
