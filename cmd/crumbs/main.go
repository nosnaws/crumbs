package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nosnaws/crumbs/internal/git"
	"github.com/nosnaws/crumbs/internal/note"
	"github.com/nosnaws/crumbs/internal/store"
	"github.com/spf13/cobra"
)

var (
	addFiles      []string
	addTags       []string
	listJSON      bool
	listFile      string
	listTag       string
	listStale     bool
	listPath      string
	listRecursive bool
	removeYes     bool
	editContent   string
	editFiles     []string
	editTags      []string
	editRefresh   bool
)

var rootCmd = &cobra.Command{
	Use:   "crumbs",
	Short: "Follow the bread crumbs",
	Long:  "A lightweight CLI tool for maintaining persistent, contextual notes about a codebase.",
}

var addCmd = &cobra.Command{
	Use:   "add [content]",
	Short: "Add a new note",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		content := args[0]

		var fileHashes map[string]string

		if len(addFiles) > 0 {
			fileHashes = make(map[string]string)
			for _, f := range addFiles {
				// Validate file exists
				if _, err := os.Stat(f); os.IsNotExist(err) {
					return fmt.Errorf("file does not exist: %s", f)
				}

				// Get git hash
				hash, err := git.GetFileHash(f)
				if err != nil {
					// Non-fatal: file might not be in a git repo
					fmt.Fprintf(os.Stderr, "warning: could not get git hash for %s: %v\n", f, err)
				} else {
					fileHashes[f] = hash
				}
			}
		}

		n := note.New(content, addFiles, addTags)
		n.FileHashes = fileHashes

		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("could not get working directory: %w", err)
		}

		s, err := store.New(cwd)
		if err != nil {
			return fmt.Errorf("could not create store: %w", err)
		}

		if err := s.Save(n); err != nil {
			return fmt.Errorf("could not save note: %w", err)
		}

		fmt.Printf("Added note %s\n", n.ID)
		return nil
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List notes",
	Long: `List notes from the current directory or a specified path.

Use --path to query notes from a path and its ancestors (walking up to project root).
Use --recursive to include notes from all subdirectories.

These flags are mutually exclusive.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Check mutual exclusivity
		if listPath != "" && listRecursive {
			return fmt.Errorf("--path and --recursive are mutually exclusive")
		}

		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("could not get working directory: %w", err)
		}

		var notes []*note.Note

		if listPath != "" {
			// Query notes from specified path and its ancestors
			dirs, err := collectPathDirs(listPath, cwd)
			if err != nil {
				return err
			}

			for _, dir := range dirs {
				s, err := store.New(dir)
				if err != nil {
					continue // Skip directories where we can't create a store
				}

				dirNotes, err := s.Load()
				if err != nil {
					continue // Skip directories where we can't load notes
				}

				notes = append(notes, dirNotes...)
			}
		} else if listRecursive {
			// Query notes from cwd and all subdirectories
			dirs, err := collectRecursiveDirs(cwd)
			if err != nil {
				return err
			}

			for _, dir := range dirs {
				s, err := store.New(dir)
				if err != nil {
					continue
				}

				dirNotes, err := s.Load()
				if err != nil {
					continue
				}

				notes = append(notes, dirNotes...)
			}
		} else {
			// Default: load from current directory only
			s, err := store.New(cwd)
			if err != nil {
				return fmt.Errorf("could not create store: %w", err)
			}

			notes, err = s.Load()
			if err != nil {
				return fmt.Errorf("could not load notes: %w", err)
			}
		}

		// Apply filters
		notes = filterNotes(notes, listFile, listTag, listStale)

		if len(notes) == 0 {
			fmt.Println("No notes found")
			return nil
		}

		if listJSON {
			fmt.Println("[")
			for i, n := range notes {
				data, err := json.Marshal(n)
				if err != nil {
					return err
				}
				if i < len(notes)-1 {
					fmt.Printf("  %s,\n", data)
				} else {
					fmt.Printf("  %s\n", data)
				}
			}
			fmt.Println("]")
			return nil
		}

		for _, n := range notes {
			staleMarker := ""
			if isStale(n) {
				staleMarker = " [stale]"
			}
			fmt.Printf("[%s]%s %s\n", n.ID, staleMarker, n.Content)
			if len(n.Files) > 0 {
				fmt.Printf("       files: %v\n", n.Files)
			}
			if len(n.Tags) > 0 {
				fmt.Printf("       tags: %v\n", n.Tags)
			}
		}

		return nil
	},
}

// filterNotes applies filters to the notes slice
func filterNotes(notes []*note.Note, fileFilter, tagFilter string, staleOnly bool) []*note.Note {
	var filtered []*note.Note

	for _, n := range notes {
		// File filter
		if fileFilter != "" {
			found := false
			for _, f := range n.Files {
				if f == fileFilter {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Tag filter
		if tagFilter != "" {
			found := false
			for _, t := range n.Tags {
				if t == tagFilter {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Stale filter
		if staleOnly && !isStale(n) {
			continue
		}

		filtered = append(filtered, n)
	}

	return filtered
}

// isStale checks if any of a note's associated files have changed
func isStale(n *note.Note) bool {
	if n.FileHashes == nil || len(n.FileHashes) == 0 {
		return false
	}

	for file, savedHash := range n.FileHashes {
		currentHash, err := git.GetFileHash(file)
		if err != nil {
			// File might not exist anymore or not in git - skip
			continue
		}
		if currentHash != savedHash {
			return true
		}
	}

	return false
}

// collectPathDirs returns directories to search for notes, walking up from targetPath
// to the project root (or filesystem root).
func collectPathDirs(targetPath, cwd string) ([]string, error) {
	// Make path absolute
	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return nil, err
	}
	_ = cwd // cwd parameter kept for API compatibility

	// Check if target exists
	info, err := os.Stat(absTarget)
	if err != nil {
		return nil, fmt.Errorf("path does not exist: %s", targetPath)
	}

	// If target is a file, use its parent directory
	dir := absTarget
	if !info.IsDir() {
		dir = filepath.Dir(absTarget)
	}

	var dirs []string

	// Walk up to project root or filesystem root
	for {
		dirs = append(dirs, dir)

		// Check if we've reached project root (.git directory)
		gitDir := filepath.Join(dir, ".git")
		if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
			break
		}

		// Move to parent
		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached filesystem root
			break
		}
		dir = parent
	}

	return dirs, nil
}

// collectRecursiveDirs walks down from startDir and returns all directories
// that contain .crumbs/notes.jsonl files.
func collectRecursiveDirs(startDir string) ([]string, error) {
	absStart, err := filepath.Abs(startDir)
	if err != nil {
		return nil, err
	}

	var dirs []string

	err = filepath.Walk(absStart, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip directories we can't read
		}

		// Check if this directory has a .crumbs/notes.jsonl
		if info.IsDir() {
			notesFile := filepath.Join(path, ".crumbs", "notes.jsonl")
			if _, err := os.Stat(notesFile); err == nil {
				dirs = append(dirs, path)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return dirs, nil
}

var removeCmd = &cobra.Command{
	Use:   "remove <id>",
	Short: "Remove a note by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("could not get working directory: %w", err)
		}

		s, err := store.New(cwd)
		if err != nil {
			return fmt.Errorf("could not create store: %w", err)
		}

		// Find and display the note first
		n, err := s.FindByID(id)
		if err != nil {
			return fmt.Errorf("could not find note: %w", err)
		}

		// Show note content
		fmt.Printf("Note to remove:\n")
		fmt.Printf("  ID: %s\n", n.ID)
		fmt.Printf("  Content: %s\n", n.Content)
		if len(n.Files) > 0 {
			fmt.Printf("  Files: %v\n", n.Files)
		}
		if len(n.Tags) > 0 {
			fmt.Printf("  Tags: %v\n", n.Tags)
		}
		fmt.Printf("  Created: %s\n", n.CreatedAt.Format("2006-01-02 15:04:05"))

		// Confirmation
		if !removeYes && isTTY() {
			fmt.Print("\nRemove this note? [y/N]: ")
			var response string
			fmt.Scanln(&response)
			if response != "y" && response != "Y" {
				fmt.Println("Cancelled")
				return nil
			}
		}

		// Perform removal
		if err := s.Remove(id); err != nil {
			return fmt.Errorf("could not remove note: %w", err)
		}

		fmt.Printf("Removed note %s\n", id)
		return nil
	},
}

// isTTY returns true if stdin is a terminal
func isTTY() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

var editCmd = &cobra.Command{
	Use:   "edit <id> [content]",
	Short: "Edit an existing note",
	Long: `Edit an existing note by ID.

Content can be provided as a positional argument or via --content flag.
Use -f/--file to replace file associations and -t/--tag to replace tags.
Use --refresh to update file hashes without changing content.`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("could not get working directory: %w", err)
		}

		s, err := store.New(cwd)
		if err != nil {
			return fmt.Errorf("could not create store: %w", err)
		}

		// Find existing note
		n, err := s.FindByID(id)
		if err != nil {
			return fmt.Errorf("could not find note: %w", err)
		}

		// Determine new content
		newContent := n.Content
		if len(args) > 1 {
			newContent = args[1]
		}
		if editContent != "" {
			newContent = editContent
		}

		// Determine new files
		newFiles := n.Files
		filesChanged := cmd.Flags().Changed("file")
		if filesChanged {
			newFiles = editFiles
		}

		// Determine new tags
		newTags := n.Tags
		tagsChanged := cmd.Flags().Changed("tag")
		if tagsChanged {
			newTags = editTags
		}

		// Validate and hash files
		var fileHashes map[string]string
		if len(newFiles) > 0 {
			fileHashes = make(map[string]string)
			for _, f := range newFiles {
				if _, err := os.Stat(f); os.IsNotExist(err) {
					return fmt.Errorf("file does not exist: %s", f)
				}
				hash, err := git.GetFileHash(f)
				if err != nil {
					fmt.Fprintf(os.Stderr, "warning: could not get git hash for %s: %v\n", f, err)
				} else {
					fileHashes[f] = hash
				}
			}
		}

		// Check if anything changed
		contentChanged := newContent != n.Content
		hashesChanged := !mapsEqual(fileHashes, n.FileHashes)

		if !contentChanged && !filesChanged && !tagsChanged && !editRefresh {
			fmt.Println("No changes specified")
			return nil
		}

		// Apply changes
		n.Content = newContent
		n.Files = newFiles
		n.Tags = newTags

		// Refresh hashes if files changed or --refresh flag
		if filesChanged || editRefresh || hashesChanged {
			n.FileHashes = fileHashes
		}

		if err := s.Update(n); err != nil {
			return fmt.Errorf("could not update note: %w", err)
		}

		fmt.Printf("Updated note %s\n", n.ID)
		return nil
	},
}

// mapsEqual compares two string maps for equality
func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func init() {
	addCmd.Flags().StringSliceVarP(&addFiles, "file", "f", nil, "Associate note with file(s)")
	addCmd.Flags().StringSliceVarP(&addTags, "tag", "t", nil, "Add tags to the note")

	listCmd.Flags().BoolVar(&listJSON, "json", false, "Output as JSON")
	listCmd.Flags().StringVarP(&listFile, "file", "f", "", "Filter by file")
	listCmd.Flags().StringVarP(&listTag, "tag", "t", "", "Filter by tag")
	listCmd.Flags().BoolVar(&listStale, "stale", false, "Show only stale notes")
	listCmd.Flags().StringVarP(&listPath, "path", "p", "", "Query notes from path and its ancestors")
	listCmd.Flags().BoolVarP(&listRecursive, "recursive", "r", false, "Include notes from subdirectories")

	removeCmd.Flags().BoolVarP(&removeYes, "yes", "y", false, "Skip confirmation prompt")

	editCmd.Flags().StringVar(&editContent, "content", "", "New note content")
	editCmd.Flags().StringSliceVarP(&editFiles, "file", "f", nil, "Replace file associations")
	editCmd.Flags().StringSliceVarP(&editTags, "tag", "t", nil, "Replace tags")
	editCmd.Flags().BoolVar(&editRefresh, "refresh", false, "Refresh file hashes without changing content")

	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(removeCmd)
	rootCmd.AddCommand(editCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
