package git

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestGetFileHash(t *testing.T) {
	// Create a temp file with known content
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	if err := os.WriteFile(testFile, []byte("hello world\n"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	hash, err := GetFileHash(testFile)
	if err != nil {
		t.Fatalf("GetFileHash failed: %v", err)
	}

	// git hash-object produces a 40-char hex string
	if len(hash) != 40 {
		t.Errorf("expected 40-char hash, got %d chars: %s", len(hash), hash)
	}

	// Should be hex
	matched, _ := regexp.MatchString("^[a-f0-9]+$", hash)
	if !matched {
		t.Errorf("expected hex hash, got %q", hash)
	}
}

func TestGetFileHashConsistent(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	if err := os.WriteFile(testFile, []byte("consistent content\n"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	hash1, err := GetFileHash(testFile)
	if err != nil {
		t.Fatalf("first GetFileHash failed: %v", err)
	}

	hash2, err := GetFileHash(testFile)
	if err != nil {
		t.Fatalf("second GetFileHash failed: %v", err)
	}

	if hash1 != hash2 {
		t.Errorf("hashes should be consistent: %s vs %s", hash1, hash2)
	}
}

func TestGetFileHashChangesWithContent(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	if err := os.WriteFile(testFile, []byte("original\n"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	hash1, err := GetFileHash(testFile)
	if err != nil {
		t.Fatalf("first GetFileHash failed: %v", err)
	}

	if err := os.WriteFile(testFile, []byte("modified\n"), 0644); err != nil {
		t.Fatalf("failed to modify test file: %v", err)
	}

	hash2, err := GetFileHash(testFile)
	if err != nil {
		t.Fatalf("second GetFileHash failed: %v", err)
	}

	if hash1 == hash2 {
		t.Error("hash should change when file content changes")
	}
}

func TestGetFileHashNonExistent(t *testing.T) {
	_, err := GetFileHash("/nonexistent/file.txt")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}
