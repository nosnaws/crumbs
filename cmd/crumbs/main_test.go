package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCollectRecursiveDirs(t *testing.T) {
	tmpDir := t.TempDir()

	// Create directory structure:
	// tmpDir/
	//   .crumbs/notes.jsonl  (root has notes)
	//   foo/
	//     .crumbs/notes.jsonl  (foo has notes)
	//     bar/
	//       .crumbs/notes.jsonl  (bar has notes)
	//       baz/  (no notes here)

	// Create .crumbs directories with notes.jsonl
	dirs := []string{
		tmpDir,
		filepath.Join(tmpDir, "foo"),
		filepath.Join(tmpDir, "foo", "bar"),
	}
	for _, dir := range dirs {
		crumbsDir := filepath.Join(dir, ".crumbs")
		if err := os.MkdirAll(crumbsDir, 0755); err != nil {
			t.Fatalf("failed to create %s: %v", crumbsDir, err)
		}
		notesFile := filepath.Join(crumbsDir, "notes.jsonl")
		if err := os.WriteFile(notesFile, []byte{}, 0644); err != nil {
			t.Fatalf("failed to create %s: %v", notesFile, err)
		}
	}

	// Create baz without notes
	bazDir := filepath.Join(tmpDir, "foo", "bar", "baz")
	if err := os.MkdirAll(bazDir, 0755); err != nil {
		t.Fatalf("failed to create baz: %v", err)
	}

	// Test recursive collection from root
	foundDirs, err := collectRecursiveDirs(tmpDir)
	if err != nil {
		t.Fatalf("collectRecursiveDirs failed: %v", err)
	}

	if len(foundDirs) != 3 {
		t.Errorf("expected 3 directories with notes, got %d: %v", len(foundDirs), foundDirs)
	}

	// Verify all expected directories are found
	expected := map[string]bool{
		tmpDir:                              true,
		filepath.Join(tmpDir, "foo"):        true,
		filepath.Join(tmpDir, "foo", "bar"): true,
	}
	for _, dir := range foundDirs {
		if !expected[dir] {
			t.Errorf("unexpected directory in results: %s", dir)
		}
		delete(expected, dir)
	}
	for dir := range expected {
		t.Errorf("missing expected directory: %s", dir)
	}
}

func TestCollectRecursiveDirsEmpty(t *testing.T) {
	tmpDir := t.TempDir()

	// No .crumbs directories at all
	foundDirs, err := collectRecursiveDirs(tmpDir)
	if err != nil {
		t.Fatalf("collectRecursiveDirs failed: %v", err)
	}

	if len(foundDirs) != 0 {
		t.Errorf("expected 0 directories, got %d: %v", len(foundDirs), foundDirs)
	}
}

func TestCollectPathDirsIncludesCwd(t *testing.T) {
	tmpDir := t.TempDir()

	// Create directory structure:
	// tmpDir/
	//   .git/  (project root marker)
	//   foo/
	//     bar/

	gitDir := filepath.Join(tmpDir, ".git")
	if err := os.Mkdir(gitDir, 0755); err != nil {
		t.Fatalf("failed to create .git: %v", err)
	}

	fooDir := filepath.Join(tmpDir, "foo")
	barDir := filepath.Join(tmpDir, "foo", "bar")
	if err := os.MkdirAll(barDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	// When cwd is tmpDir and we query --path foo/bar,
	// the result should include tmpDir (cwd) since it's an ancestor
	dirs, err := collectPathDirs(barDir, tmpDir)
	if err != nil {
		t.Fatalf("collectPathDirs failed: %v", err)
	}

	// Should include: bar, foo, tmpDir (project root)
	expected := map[string]bool{
		barDir:  true,
		fooDir:  true,
		tmpDir:  true,
	}

	if len(dirs) != len(expected) {
		t.Errorf("expected %d directories, got %d: %v", len(expected), len(dirs), dirs)
	}

	for _, dir := range dirs {
		if !expected[dir] {
			t.Errorf("unexpected directory: %s", dir)
		}
		delete(expected, dir)
	}
	for dir := range expected {
		t.Errorf("missing expected directory: %s", dir)
	}
}

func TestCollectPathDirsSameDirAsCwd(t *testing.T) {
	tmpDir := t.TempDir()

	// Create .git to mark project root
	gitDir := filepath.Join(tmpDir, ".git")
	if err := os.Mkdir(gitDir, 0755); err != nil {
		t.Fatalf("failed to create .git: %v", err)
	}

	// When --path ./ is used (same as cwd), should include cwd
	dirs, err := collectPathDirs(tmpDir, tmpDir)
	if err != nil {
		t.Fatalf("collectPathDirs failed: %v", err)
	}

	// Should include at least tmpDir itself
	if len(dirs) == 0 {
		t.Error("expected at least cwd to be included, got 0 directories")
	}

	found := false
	for _, dir := range dirs {
		if dir == tmpDir {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("cwd (%s) not found in results: %v", tmpDir, dirs)
	}
}
