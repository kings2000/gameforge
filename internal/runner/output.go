package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func PrepareOutputPath(request BuildRequest) (string, error) {
	gameName := filepath.Base(
		filepath.Clean(request.ProjectPath),
	)

	platform := strings.ToLower(request.Platform)

	extension := ""

	switch platform {
	case "windows":
		extension = ".exe"
	case "linux":
		extension = ""
	case "macos":
		extension = ".app"
	default:
		return "", fmt.Errorf("unsupported platform: %s", request.Platform)
	}

	platformDir := filepath.Join(request.OutputPath, platform)

	if err := os.MkdirAll(platformDir, 0755); err != nil {
		return "", err
	}

	filename := gameName + extension

	return filepath.Join(platformDir, filename), nil
}
