# Crumbs

> Follow the bread crumbs

A lightweight CLI tool for maintaining persistent, contextual notes about a codebase—designed for both humans and AI coding agents.

## Installation

```bash
go install github.com/nosnaws/crumbs/cmd/crumbs@latest
```

Or build from source:

```bash
git clone https://github.com/nosnaws/crumbs.git
cd crumbs
go build -o crumbs ./cmd/crumbs
```

## Quick Start

```bash
# Add a simple note
crumbs add "Remember to update the API docs"

# Add a note associated with a file
crumbs add -f src/auth.go "Watch for race condition in token refresh"

# Add a tagged note
crumbs add -t todo -t urgent "Refactor database connection pooling"

# List all notes
crumbs list

# List notes as JSON (for AI agents/tooling)
crumbs list --json
```

## Commands

### `crumbs add [content]`

Add a new note to the current directory's crumbs store.

**Flags:**
- `-f, --file <path>` - Associate the note with a specific file. The file must exist. Crumbs will store the git hash of the file for staleness detection.
- `-t, --tag <tag>` - Add tags to the note. Can be specified multiple times.

**Examples:**

```bash
# Simple note
crumbs add "Database migrations require manual review"

# File-associated note
crumbs add -f internal/auth/oauth.go "OAuth refresh token logic is complex"

# Tagged note
crumbs add -t todo -t backend "Add rate limiting to API endpoints"

# Combining flags
crumbs add -f cmd/server/main.go -t critical "Server startup order matters"
```

### `crumbs list`

List notes from the current directory or explore notes across the project.

**Flags:**
- `-r, --recursive` - Include notes from all subdirectories
- `-p, --path <path>` - Query notes from a path and its ancestors (up to project root)
- `-f, --file <path>` - Filter by associated file
- `-t, --tag <tag>` - Filter by tag
- `--stale` - Show only stale notes (associated file has changed)
- `--json` - Output as JSON array

**Examples:**

```bash
# Notes from current directory only
crumbs list

# All notes in project (recursive)
crumbs list -r

# Context for a specific path (walks up to project root)
crumbs list --path src/auth/oauth.go

# Filter by tag
crumbs list -t todo

# Combine filters
crumbs list -r -t critical --json
```

**Human-readable output:**

```
[a1b2c3d4] Remember to update the API docs
[e5f6g7h8] Watch for race condition in token refresh
       files: [src/auth.go]
       tags: [critical]
```

**JSON output (`--json`):**

```json
[
  {"id":"a1b2c3d4","content":"Remember to update the API docs","created_at":"2024-01-15T10:30:00Z"},
  {"id":"e5f6g7h8","content":"Watch for race condition","files":["src/auth.go"],"tags":["critical"],"created_at":"2024-01-15T10:31:00Z","file_hash":"abc123def456"}
]
```

## Storage

Notes are stored in `.crumbs/notes.jsonl` in the current directory:

```
project/
├── .crumbs/
│   └── notes.jsonl
├── src/
└── ...
```

- **Format:** JSON Lines (one JSON object per line)
- **Location:** Created automatically on first `crumbs add`
- **Git:** `.crumbs/` is automatically added to `.gitignore` in git repositories

### Note Schema

```json
{
  "id": "a1b2c3d4",
  "content": "Note text here",
  "files": ["path/to/file.go"],
  "tags": ["todo", "important"],
  "created_at": "2024-01-15T10:30:00Z",
  "file_hash": "ce013625030ba8dba906f756967f9e9ca394464a"
}
```

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | 8-character unique identifier |
| `content` | string | The note text |
| `files` | string[] | Associated file paths (optional) |
| `tags` | string[] | Tags for categorization (optional) |
| `created_at` | string | ISO 8601 timestamp |
| `file_hash` | string | Git object hash of associated file (optional) |

## Git Integration

When associating a note with a file (`-f` flag), crumbs stores the current git hash of that file using `git hash-object`. This enables staleness detection—if the file changes, the note can be flagged as potentially outdated.

**Note:** Git integration is non-blocking. If the file isn't in a git repository or git isn't available, the note is still created (with a warning printed to stderr).

## Use Cases

### For AI Coding Agents

```bash
# Agent learns about codebase patterns
crumbs add -f src/api/handler.go "All handlers must validate auth tokens first"

# Agent discovers a gotcha
crumbs add -f internal/cache/redis.go -t gotcha "Connection pool exhaustion under load"

# Agent retrieves context at session start
crumbs list --json
```

### For Humans

```bash
# Leave a reminder about tricky code
crumbs add -f pkg/parser/ast.go "Edge case: nested generics break on line 142"

# Document a decision
crumbs add -t decision "Using SQLite for local dev, Postgres for prod"

# Quick TODO
crumbs add -t todo "Add retry logic to external API calls"
```

## Agent Configuration

Add the following to your `CLAUDE.md`, `AGENTS.md`, or agent system prompt to enable persistent memory across sessions:

````markdown
## Crumbs - Persistent Notes

This project uses `crumbs` for persistent notes. Always check for notes and leave notes for future sessions.

### Before Starting Work
Read all existing notes:
```bash
crumbs list -r --json
```

### When Reading Files
Check for context about files you're working with:
```bash
crumbs list --path src/auth/handler.go --json
```

### After Completing a Task
Consider what you learned. Should you:
- **Add a note** about something non-obvious or important?
- **Update a note** that's now outdated or incomplete?
- **Remove a note** that's no longer relevant?

```bash
crumbs add -t quirk -f src/auth.go "Token refresh silently fails if cache is cold"
crumbs edit <id> --refresh           # Update file hashes if content changed
crumbs remove <id>                   # Remove obsolete notes
```

### Tags
Use tags to categorize notes. Core tags:

| Tag | Meaning |
|-----|---------|
| `important` | Critical context—always read this |
| `todo` | Work that needs to be done |
| `quirk` | Unexpected behavior, edge cases, hard-to-debug issues |

Add your own tags as needed (e.g., `decision`, `perf`, `security`).

### Examples
```bash
crumbs add -t important "All API responses must include request-id header"
crumbs add -t todo -f src/api.go "Add retry logic for transient failures"
crumbs add -t quirk "Database returns null for empty arrays, not []"
```
````

---

## Development

```bash
# Run tests
go test ./...

# Build
go build -o crumbs ./cmd/crumbs

# Install locally
go install ./cmd/crumbs
```

## Project Structure

```
crumbs/
├── cmd/crumbs/
│   └── main.go           # CLI entry point (Cobra)
├── internal/
│   ├── note/
│   │   ├── note.go       # Note struct, ID generation
│   │   └── note_test.go
│   ├── store/
│   │   ├── store.go      # JSONL persistence
│   │   └── store_test.go
│   └── git/
│       ├── git.go        # Git hash integration
│       └── git_test.go
├── go.mod
└── go.sum
```

## License

MIT
