package runner

import (
	"fmt"
	"os"
	"strings"
)

func ValidateBuildRequest(request BuildRequest) error {
	if strings.TrimSpace(request.Engine) == "" {
		return fmt.Errorf("engine is required")
	}

	if strings.TrimSpace(request.ProjectPath) == "" {
		return fmt.Errorf("project path is required")
	}

	if strings.TrimSpace(request.EnginePath) == "" {
		return fmt.Errorf("engine executable path is required")
	}

	if strings.TrimSpace(request.Platform) == "" {
		return fmt.Errorf("platform is required")
	}

	if strings.TrimSpace(request.OutputPath) == "" {
		return fmt.Errorf("output path is required")
	}

	projectInfo, err := os.Stat(request.ProjectPath)
	if err != nil {
		return fmt.Errorf("invalid project path: %w", err)
	}

	if !projectInfo.IsDir() {
		return fmt.Errorf("project path must be a directory")
	}

	engineInfo, err := os.Stat(request.EnginePath)
	if err != nil {
		return fmt.Errorf("invalid engine path: %w", err)
	}

	if engineInfo.IsDir() {
		return fmt.Errorf("engine path must point to an executable")
	}

	switch strings.ToLower(request.Engine) {
	case "godot", "unity", "unreal", "custom":
	default:
		return fmt.Errorf("unsupported engine: %s", request.Engine)
	}

	return nil
}
