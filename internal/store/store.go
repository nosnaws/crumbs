package store

import (
	"bufio"
	"encoding/json"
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
		notes = append(notes, &n)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return notes, nil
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
