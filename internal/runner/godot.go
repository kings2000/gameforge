package runner

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type GodotAdapter struct{}

func (g GodotAdapter) Build(request BuildRequest) (BuildResult, error) {
	return g.BuildStreaming(request, nil)
}

func (g GodotAdapter) BuildStreaming(request BuildRequest, onOutput func(string),
) (result BuildResult, err error) {

	result.ID = uuid.NewString()
	result.StartedAt = time.Now()

	defer func() {
		result.FinishedAt = time.Now()
		result.Duration = result.FinishedAt.Sub(result.StartedAt)
	}()

	if request.Preset == "" {
		err = fmt.Errorf("export preset is required")
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	config, err := CreateBuildConfig(request)
	if err != nil {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	engineVersion, err := DetectGodotVersion(request.EnginePath)
	if err != nil {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorEngine, err)
		return result, err
	}

	result.EngineVersion = engineVersion

	args := []string{
		"--headless",
		"--path",
		config.ProjectPath,
		"--export-release",
		config.Preset,
		config.OutputPath,
	}

	commandResult, err := RunCommandStreaming(
		config.EnginePath,
		onOutput,
		args...,
	)

	result.Output = commandResult.Output
	result.ExitCode = commandResult.ExitCode
	result.Started = commandResult.Started

	if !commandResult.Started {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorEngine, err)
		return result, err
	}

	if err != nil {
		result.Status = BuildFailed
		SetBuildError(&result, BuildErrorExecution, err)
		return result, err
	}

	size, err := VerifyArtifact(config.OutputPath)
	if err != nil {
		result.Status = BuildFailed
		SetBuildError(&result, BuildErrorArtifact, err)
		return result, err
	}

	result.Status = BuildSuccess
	result.Artifact = config.OutputPath
	result.ArtifactSize = size

	return result, nil
}

func DetectGodotVersion(enginePath string) (string, error) {
	result, err := RunCommand(enginePath, "--version")
	if err != nil {
		return "", fmt.Errorf(
			"failed to detect Godot version: %w. Output: %s",
			err,
			result.Output,
		)
	}

	version := strings.TrimSpace(result.Output)
	if version == "" {
		return "", fmt.Errorf("Godot returned an empty version")
	}

	return version, nil
}
