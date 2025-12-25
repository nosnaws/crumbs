package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nosnaws/crumbs/internal/note"
)

func TestStoreCreatesDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	_ = s

	crumbsDir := filepath.Join(tmpDir, ".crumbs")
	if _, err := os.Stat(crumbsDir); os.IsNotExist(err) {
		t.Error(".crumbs directory was not created")
	}
}

func TestStoreSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	n := note.New("test content", []string{"file.go"}, []string{"todo"})

	if err := s.Save(n); err != nil {
		t.Fatalf("failed to save note: %v", err)
	}

	notes, err := s.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if len(notes) != 1 {
		t.Fatalf("expected 1 note, got %d", len(notes))
	}

	if notes[0].Content != "test content" {
		t.Errorf("expected content %q, got %q", "test content", notes[0].Content)
	}

	if notes[0].ID != n.ID {
		t.Errorf("expected ID %q, got %q", n.ID, notes[0].ID)
	}
}

func TestStoreAppendsNotes(t *testing.T) {
	tmpDir := t.TempDir()

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	n1 := note.New("first note", nil, nil)
	n2 := note.New("second note", nil, nil)

	if err := s.Save(n1); err != nil {
		t.Fatalf("failed to save first note: %v", err)
	}

	if err := s.Save(n2); err != nil {
		t.Fatalf("failed to save second note: %v", err)
	}

	notes, err := s.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if len(notes) != 2 {
		t.Fatalf("expected 2 notes, got %d", len(notes))
	}
}

func TestStoreUpdatesGitignore(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a .git directory to simulate a git repo
	gitDir := filepath.Join(tmpDir, ".git")
	if err := os.Mkdir(gitDir, 0755); err != nil {
		t.Fatalf("failed to create .git directory: %v", err)
	}

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	n := note.New("test", nil, nil)
	if err := s.Save(n); err != nil {
		t.Fatalf("failed to save note: %v", err)
	}

	gitignorePath := filepath.Join(tmpDir, ".gitignore")
	content, err := os.ReadFile(gitignorePath)
	if err != nil {
		t.Fatalf("failed to read .gitignore: %v", err)
	}

	if !strings.Contains(string(content), ".crumbs/") {
		t.Error(".gitignore should contain .crumbs/")
	}
}

func TestStoreDoesNotDuplicateGitignoreEntry(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a .git directory
	gitDir := filepath.Join(tmpDir, ".git")
	if err := os.Mkdir(gitDir, 0755); err != nil {
		t.Fatalf("failed to create .git directory: %v", err)
	}

	// Create .gitignore with existing .crumbs/ entry
	gitignorePath := filepath.Join(tmpDir, ".gitignore")
	if err := os.WriteFile(gitignorePath, []byte(".crumbs/\n"), 0644); err != nil {
		t.Fatalf("failed to create .gitignore: %v", err)
	}

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	n := note.New("test", nil, nil)
	if err := s.Save(n); err != nil {
		t.Fatalf("failed to save note: %v", err)
	}

	content, err := os.ReadFile(gitignorePath)
	if err != nil {
		t.Fatalf("failed to read .gitignore: %v", err)
	}

	count := strings.Count(string(content), ".crumbs/")
	if count != 1 {
		t.Errorf("expected 1 .crumbs/ entry, got %d", count)
	}
}

func TestLoadEmptyStore(t *testing.T) {
	tmpDir := t.TempDir()

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	notes, err := s.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if len(notes) != 0 {
		t.Errorf("expected 0 notes, got %d", len(notes))
	}
}
