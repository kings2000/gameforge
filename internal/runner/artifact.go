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
	ID          string
	BuildID     string
	ProjectPath string
	Name        string
	Path        string
	Engine      string
	Platform    string
	Size        int64
	CreatedAt   time.Time
	Checksum    string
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
