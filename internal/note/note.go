package note

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type Note struct {
	ID         string            `json:"id"`
	Content    string            `json:"content"`
	Files      []string          `json:"files,omitempty"`
	Tags       []string          `json:"tags,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	FileHash   string            `json:"file_hash,omitempty"`   // Deprecated: for backward compat
	FileHashes map[string]string `json:"file_hashes,omitempty"` // file path -> git hash
}

// Migrate converts old file_hash format to file_hashes map.
// Called on load to ensure backward compatibility.
func (n *Note) Migrate() {
	if n.FileHash != "" && len(n.Files) > 0 && n.FileHashes == nil {
		n.FileHashes = map[string]string{n.Files[0]: n.FileHash}
		n.FileHash = ""
	}
}

func New(content string, files []string, tags []string) *Note {
	return &Note{
		ID:        generateID(),
		Content:   content,
		Files:     files,
		Tags:      tags,
		CreatedAt: time.Now(),
	}
}

func generateID() string {
	bytes := make([]byte, 4)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
