package runner

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"time"
)

type Artifact struct {
	ID          string    `json:"id"`
	BuildID     string    `json:"build_id"`
	ProjectPath string    `json:"project_path"`
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	Engine      string    `json:"engine"`
	Platform    string    `json:"platform"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
	Checksum    string    `json:"checksum"`
}

func VerifyArtifact(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("artifact not found: %w", err)
	}

	if !info.Mode().IsRegular() {
		return 0, fmt.Errorf("artifact is not a regular file: %s", path)
	}

	if info.Size() == 0 {
		return 0, fmt.Errorf("artifact is empty: %s", path)
	}

	return info.Size(), nil
}

func CalculateChecksum(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open artifact for checksum: %w", err)
	}
	defer file.Close()

	hash := sha256.New()

	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("calculate artifact checksum: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}
