package note

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type Note struct {
	ID        string    `json:"id"`
	Content   string    `json:"content"`
	Files     []string  `json:"files,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	FileHash  string    `json:"file_hash,omitempty"`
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
