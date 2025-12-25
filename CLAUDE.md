# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Test Commands

```bash
go build ./...                      # Build all packages
go test ./...                       # Run all tests
go test ./internal/note             # Run tests for a single package
go test ./internal/store -run TestSave  # Run a specific test

go build -o crumbs ./cmd/crumbs     # Build the CLI binary
go install ./cmd/crumbs             # Install CLI to $GOPATH/bin
```

After making changes, re-install the CLI globally:
```bash
go install github.com/nosnaws/crumbs/cmd/crumbs
```

## Architecture

**CLI Layer** (`cmd/crumbs/main.go`): Cobra-based CLI with `add`, `list`, `edit`, and `remove` commands. Handles flag parsing, user output, and orchestrates the internal packages.

**Internal Packages** (`internal/`):
- `note`: Note struct with 8-char hex IDs, JSON serialization, and `New()` constructor
- `store`: JSONL persistence in `.crumbs/notes.jsonl`, auto-creates directory, updates `.gitignore`
- `git`: Shells out to `git hash-object` for file content hashing (non-blocking, warns on failure)

**Data Flow**: CLI creates `Note` via `note.New()` → `Store.Save()` appends to JSONL → `Store.Load()` reads back as slice of notes. `Store.Update()` replaces a note by ID (rewriting the file).

## Crumbs - Persistent Notes

Use `crumbs` for persistent notes and context. Use it to remember important information across sessions.

### Reading Context
At the start of a task, check for existing notes:
```bash
crumbs list                      # All notes from current directory
crumbs list --json               # All notes as JSON
crumbs list -r                   # All notes from cwd and subdirectories
crumbs list -f src/auth.go       # Filter by file
crumbs list -t todo              # Filter by tag
crumbs list --stale              # Show stale notes (file changed since note was created)
crumbs list --path src/auth      # Notes from src/auth and its ancestors
```

### Writing Notes
When you discover something important about the codebase, save it:
```bash
# General insight
crumbs add "API rate limits are 100 req/min per user"

# File-specific note (tracks file changes)
crumbs add -f src/auth.go "Token refresh has race condition under load"

# Multiple files
crumbs add -f src/auth.go -f src/session.go "These files share auth state"

# Categorized note
crumbs add -t gotcha "Database migrations must run before deploying"
crumbs add -t todo "Add input validation to user endpoints"
crumbs add -t decision "Using UUIDs instead of auto-increment IDs"
```

### Removing Notes
When a note is no longer relevant:
```bash
crumbs remove <id>      # Interactive confirmation
crumbs remove <id> -y   # Skip confirmation
```

### Editing Notes
When you need to update an existing note:
```bash
crumbs edit <id> "new content"       # Update content
crumbs edit <id> --content "new"     # Alternative syntax
crumbs edit <id> -f new.go           # Replace file associations
crumbs edit <id> -t newtag           # Replace tags
crumbs edit <id> --refresh           # Refresh file hashes (resolves staleness)
```

### When to Write Notes
- Discovered a non-obvious behavior or gotcha
- Found a bug or potential issue
- Made an architectural decision
- Learned something that would help future sessions
- Encountered a pattern that should be followed
