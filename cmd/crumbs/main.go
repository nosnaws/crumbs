package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/nosnaws/crumbs/internal/git"
	"github.com/nosnaws/crumbs/internal/note"
	"github.com/nosnaws/crumbs/internal/store"
	"github.com/spf13/cobra"
)

var (
	addFile string
	addTags []string
	listJSON bool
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

		var files []string
		var fileHash string

		if addFile != "" {
			// Validate file exists
			if _, err := os.Stat(addFile); os.IsNotExist(err) {
				return fmt.Errorf("file does not exist: %s", addFile)
			}
			files = []string{addFile}

			// Get git hash
			hash, err := git.GetFileHash(addFile)
			if err != nil {
				// Non-fatal: file might not be in a git repo
				fmt.Fprintf(os.Stderr, "warning: could not get git hash: %v\n", err)
			} else {
				fileHash = hash
			}
		}

		n := note.New(content, files, addTags)
		n.FileHash = fileHash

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
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("could not get working directory: %w", err)
		}

		s, err := store.New(cwd)
		if err != nil {
			return fmt.Errorf("could not create store: %w", err)
		}

		notes, err := s.Load()
		if err != nil {
			return fmt.Errorf("could not load notes: %w", err)
		}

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
			fmt.Printf("[%s] %s\n", n.ID, n.Content)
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

func init() {
	addCmd.Flags().StringVarP(&addFile, "file", "f", "", "Associate note with a file")
	addCmd.Flags().StringSliceVarP(&addTags, "tag", "t", nil, "Add tags to the note")

	listCmd.Flags().BoolVar(&listJSON, "json", false, "Output as JSON")

	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
