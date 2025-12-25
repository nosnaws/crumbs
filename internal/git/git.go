package git

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func GetFileHash(path string) (string, error) {
	// Check file exists first
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("file does not exist: %s", path)
	}

	cmd := exec.Command("git", "hash-object", path)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git hash-object failed: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}
