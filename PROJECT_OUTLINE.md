# Crumbs
> Follow the bread crumbs

A lightweight CLI tool for maintaining persistent, contextual notes about a codebase—designed for both humans and AI coding agents.

## Problem

AI coding agents lose context between sessions and lack a simple way to build up understanding of a codebase over time. Humans similarly need quick ways to leave notes about gotchas, decisions, or areas needing attention. There's no lightweight, git-aware system for this shared scratchpad.

## Core Concept

Crumbs provides directory-scoped sticky notes that can be associated with specific files. By tracking git hashes, it detects when referenced files have changed—alerting users (human or AI) when notes may be stale.

## Features

### Notes
- Quick text notes scoped to the current directory/project
- Optional association with specific files
- Tags for categorization

### Git Integration
- Stores git commit hash when a note references a file
- Flags notes as stale when associated files have changed since the note was created

### Dual Interface
- **Human mode** (default): Readable output, colored formatting, scope labels
- **Machine mode** (`--json`): Structured JSON for AI agents and tooling integration

## CLI Interface

```
crumbs add "Note content here"              # Quick note
crumbs add -f src/auth.go "Watch for race condition"  # File-associated
crumbs add -t todo "Refactor this later"    # Tagged note

crumbs list                                 # Show all notes
crumbs list -f src/auth.go                  # Notes for specific file
crumbs list --stale                         # Show stale notes
crumbs list --json                          # Machine-readable output

crumbs check                                # Check for stale notes

crumbs remove <id>                          # Delete a note
crumbs edit <id>                            # Edit existing note

crumbs context                              # Aggregated context for agents
crumbs context --json                       # Machine-readable context dump
```

## Data Storage

Notes stored in `.crumbs/` directory at any level:
- `.crumbs/notes.json` — Note data for that directory scope
- Git-ignored by default or optionally committed for team sharing

### Path Queries

Query notes for any path without changing directories:

```
crumbs list --path src/auth       # Notes from src/auth/.crumbs/
crumbs list --path src/auth.go    # Notes associated with src/auth.go
```

This lets you check notes about a specific area of the codebase without getting your current directory's notes mixed in.

### Note Schema

```json
{
  "id": "uuid",
  "content": "Note text",
  "files": ["optional/path/to/file.go"],
  "tags": ["todo", "gotcha"],
  "created_at": "2024-01-15T10:30:00Z",
  "file_hashes": {"optional/path/to/file.go": "abc123def456..."}
}
```

## Staleness Detection

A note is considered stale when any of its associated files' current git hash differs from the stored hash in `file_hashes`. Only file-associated notes can become stale.

The `crumbs check` command surfaces stale notes. Editing a note updates its `file_hashes` to the current state.

## Use Cases

**For AI Agents**
- Store learnings about codebase patterns
- Track areas that caused issues
- Maintain context across sessions via `crumbs list --json`

**For Humans**
- Quick reminders about tricky code
- Document decisions not worth a full comment
- See what AI agents have noted about the codebase

## Future Considerations

- Relationships between notes

### Agent Hook Integration

Crumbs is designed to integrate into AI agent initialization workflows, ensuring agents always have relevant context before starting work.

**Hook Output**

```
crumbs context               # Formatted summary for agent consumption
crumbs context --json        # Structured for programmatic parsing
```

The `context` command provides a consolidated view optimized for agent prompts:
- All notes from current directory
- Stale notes flagged
- File associations relevant to the working directory
- Compact format to minimize token usage

**Example Agent Hook**

```bash
# In agent initialization / system prompt injection
CONTEXT=$(crumbs context --json)

# Or as a shell hook
cd() {
  builtin cd "$@" && crumbs check --quiet
}
```

**Agentic Workflow Example**

1. Agent starts task → CLI calls `crumbs list` → receives project context
2. Agent discovers gotcha → calls `crumbs add` with learning
3. Agent modifies file → `crumbs check` flags related notes as stale
4. Human reviews stale notes → edits or removes as needed

## Implementation Status

### Core Infrastructure
- [x] Go project structure (`cmd/crumbs` + `internal/`)
- [x] Cobra CLI framework
- [x] JSONL storage format (`.crumbs/notes.jsonl`)
- [x] 8-character random note IDs
- [x] Auto-add `.crumbs/` to `.gitignore`
- [x] Unit tests for all packages

### Commands

#### `add` Command
- [x] Basic note creation (`crumbs add "content"`)
- [x] File association (`-f, --file`)
- [x] File existence validation
- [x] Tag support (`-t, --tag`)
- [x] Git hash capture for associated files

#### `list` Command
- [x] Human-readable output
- [x] JSON output (`--json`)
- [x] Filter by file (`-f`)
- [x] Filter by tag (`-t`)
- [x] Show stale notes only (`--stale`)

#### `check` Command
- [ ] Detect stale notes (file hash changed)
- [ ] Summary output
- [ ] `--quiet` flag for hooks

#### `remove` Command
- [x] Delete note by ID
- [x] Confirmation prompt

#### `edit` Command
- [x] Edit note content
- [x] Update file hash on edit

#### `context` Command
- [ ] Aggregated context dump
- [ ] JSON output (`--json`)
- [ ] Compact format for agent prompts

### Git Integration
- [x] `git hash-object` for file hashing
- [x] Non-blocking (works outside git repos)
- [x] Staleness detection in `list` (with `--stale` filter)

### Path Queries
- [x] Current directory scope (default)
- [x] `--path` flag to query notes from a specific directory and its parents (excluding cwd)
- [x] `--path` with file path resolves to parent directory

### Output Formatting
- [x] Basic human-readable format
- [x] JSON array output (compact objects)
- [ ] Colored terminal output
- [x] Stale note indicators
