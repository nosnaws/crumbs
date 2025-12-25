package note

import (
	"regexp"
	"testing"
	"time"
)

func TestNewNote(t *testing.T) {
	content := "Test note content"
	files := []string{"path/to/file.go"}
	tags := []string{"todo", "important"}

	n := New(content, files, tags)

	if n.Content != content {
		t.Errorf("expected content %q, got %q", content, n.Content)
	}

	if len(n.Files) != 1 || n.Files[0] != files[0] {
		t.Errorf("expected files %v, got %v", files, n.Files)
	}

	if len(n.Tags) != 2 || n.Tags[0] != tags[0] || n.Tags[1] != tags[1] {
		t.Errorf("expected tags %v, got %v", tags, n.Tags)
	}

	if n.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}

	if time.Since(n.CreatedAt) > time.Second {
		t.Error("CreatedAt should be recent")
	}
}

func TestNewNoteGeneratesID(t *testing.T) {
	n := New("content", nil, nil)

	if len(n.ID) != 8 {
		t.Errorf("expected ID length 8, got %d", len(n.ID))
	}

	// ID should be alphanumeric
	matched, _ := regexp.MatchString("^[a-zA-Z0-9]+$", n.ID)
	if !matched {
		t.Errorf("expected alphanumeric ID, got %q", n.ID)
	}
}

func TestNewNoteGeneratesUniqueIDs(t *testing.T) {
	ids := make(map[string]bool)

	for i := 0; i < 100; i++ {
		n := New("content", nil, nil)
		if ids[n.ID] {
			t.Errorf("duplicate ID generated: %s", n.ID)
		}
		ids[n.ID] = true
	}
}

func TestNoteWithFileHash(t *testing.T) {
	n := New("content", []string{"file.go"}, nil)
	n.FileHash = "abc123def"

	if n.FileHash != "abc123def" {
		t.Errorf("expected FileHash %q, got %q", "abc123def", n.FileHash)
	}
}
