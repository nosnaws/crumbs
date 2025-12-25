package store

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nosnaws/crumbs/internal/note"
)

const (
	crumbsDir     = ".crumbs"
	notesFileName = "notes.jsonl"
)

type Store struct {
	dir      string
	notesFile string
}

func New(baseDir string) (*Store, error) {
	dir := filepath.Join(baseDir, crumbsDir)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	return &Store{
		dir:      dir,
		notesFile: filepath.Join(dir, notesFileName),
	}, nil
}

func (s *Store) Save(n *note.Note) error {
	if err := s.updateGitignore(); err != nil {
		return err
	}

	f, err := os.OpenFile(s.notesFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	data, err := json.Marshal(n)
	if err != nil {
		return err
	}

	_, err = f.Write(append(data, '\n'))
	return err
}

func (s *Store) Load() ([]*note.Note, error) {
	f, err := os.Open(s.notesFile)
	if os.IsNotExist(err) {
		return []*note.Note{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var notes []*note.Note
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var n note.Note
		if err := json.Unmarshal(scanner.Bytes(), &n); err != nil {
			return nil, err
		}
		n.Migrate()
		notes = append(notes, &n)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return notes, nil
}

// FindByID retrieves a single note by its ID.
func (s *Store) FindByID(id string) (*note.Note, error) {
	notes, err := s.Load()
	if err != nil {
		return nil, err
	}

	for _, n := range notes {
		if n.ID == id {
			return n, nil
		}
	}

	return nil, fmt.Errorf("note not found: %s", id)
}

// Update replaces a note by ID with the provided note.
func (s *Store) Update(n *note.Note) error {
	notes, err := s.Load()
	if err != nil {
		return err
	}

	found := false
	for i, existing := range notes {
		if existing.ID == n.ID {
			notes[i] = n
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("note not found: %s", n.ID)
	}

	return s.rewriteNotes(notes)
}

// Remove deletes a note by ID by rewriting the JSONL file.
func (s *Store) Remove(id string) error {
	notes, err := s.Load()
	if err != nil {
		return err
	}

	var remaining []*note.Note
	found := false
	for _, n := range notes {
		if n.ID == id {
			found = true
			continue
		}
		remaining = append(remaining, n)
	}

	if !found {
		return fmt.Errorf("note not found: %s", id)
	}

	return s.rewriteNotes(remaining)
}

// rewriteNotes atomically replaces the notes file with the given notes.
func (s *Store) rewriteNotes(notes []*note.Note) error {
	tmpFile := s.notesFile + ".tmp"

	f, err := os.Create(tmpFile)
	if err != nil {
		return err
	}

	for _, n := range notes {
		data, err := json.Marshal(n)
		if err != nil {
			f.Close()
			os.Remove(tmpFile)
			return err
		}
		if _, err := f.Write(append(data, '\n')); err != nil {
			f.Close()
			os.Remove(tmpFile)
			return err
		}
	}

	if err := f.Close(); err != nil {
		os.Remove(tmpFile)
		return err
	}

	return os.Rename(tmpFile, s.notesFile)
}

func (s *Store) updateGitignore() error {
	// Find .git directory (parent of .crumbs)
	baseDir := filepath.Dir(s.dir)
	gitDir := filepath.Join(baseDir, ".git")

	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		// Not a git repo, skip
		return nil
	}

	gitignorePath := filepath.Join(baseDir, ".gitignore")

	// Check if .crumbs/ already in .gitignore
	if content, err := os.ReadFile(gitignorePath); err == nil {
		if strings.Contains(string(content), ".crumbs/") {
			return nil
		}
	}

	// Append .crumbs/ to .gitignore
	f, err := os.OpenFile(gitignorePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(".crumbs/\n")
	return err
}
