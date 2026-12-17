# AI Agent Guide for jira-cli

This tool is **designed for AI agents first, humans second**. Interface design prioritizes agent ease of use above all else.

## Critical Rules for Agents

1. **NO DATA MODIFICATION WITHOUT PERMISSION** — Never use `create`, `update`, `transition`, `link` or `comment` commands (except `comment --dry-run`, `transition KEY` without target, `transition --dry-run`, `link` without arguments and `link --dry-run`) during testing or autonomous operation without explicit user approval. This is strictly forbidden.

2. **Always use `--output json`** — Required for reliable parsing and programmatic use.

3. **YAML input for mutations** — `create` and `update` accept structured YAML via stdin.

4. **No interactive prompts** — All commands are fully automatable.

## Commands

### Read Operations (safe for testing)
- `ls` — List issues with filters
- `issue KEY` — Get issue details  
- `search "JQL"` — Advanced JQL queries

### Write Operations (require user approval)
- `create` — Create issue from YAML stdin
- `update --issue-key KEY` — Update issue from YAML stdin
- `transition KEY TARGET` — Change status. `transition KEY` without target lists available transitions and `--dry-run` previews (both safe)
- `link FROM TO --type TYPE` — Link issues, reading "FROM <type> TO". `link` without arguments lists link types and `--dry-run` previews (both safe)
- `comment KEY` — Add comment (Jira wiki markup) from `--file PATH`, `--body TEXT` or stdin. `--dry-run` previews without contacting Jira (safe)

## Key Points

- Auth via macOS Keychain (pre-configured by user)
- Output flattened for LLM context efficiency
- Epic issues include children in `epicChildren` field
- Labels are replaced on update, not merged
- Issue types vary by instance (use `ls` to discover)
- `epicName` required when creating Epos/Epic issues (customfield_10764)
- `epicLink` links stories/tasks to epics (customfield_10761)
- `parent` for subtasks only (built-in Jira field)
- `parentLink` for Epic → Del-leveranse hierarchy (customfield_13677)
- Link type names are localized (e.g. `Relatert`, `Blokkerer`); run `link -o json` to list them. `--type` accepts name, ID, outward or inward description; inward reverses direction
- `links:` in `create`/`update` YAML adds links (`type` + `issue`); existing links are kept
- `assignee` takes a username (e.g. `k77319`) on create and update
- Comments are Jira wiki markup, not Markdown. Prefer `--file` for multiline text (heredocs are unreliable in some terminals)

## Basic Examples

```bash
# List issues (safe)
jira-cli ls --project MUP --mine --output json

# Get details (safe)
jira-cli issue MUP-123 --output json

# Create (REQUIRES USER APPROVAL)
echo 'project: MUP
summary: Task title
type: Task' | jira-cli create --output json

# Update (REQUIRES USER APPROVAL)
echo 'summary: New title' | jira-cli update --issue-key MUP-123 --output json

# List link types and preview a link (safe)
jira-cli link -o json
jira-cli link MUP-123 MUP-100 --type Relatert --dry-run --output json

# Link issues (REQUIRES USER APPROVAL)
jira-cli link MUP-123 MUP-100 --type Relatert --output json

# Preview a comment (safe, no Jira call)
jira-cli comment MUP-123 --file comment.txt --dry-run --output json

# Add comment (REQUIRES USER APPROVAL of issue key and text)
jira-cli comment MUP-123 --file comment.txt --output json
```
