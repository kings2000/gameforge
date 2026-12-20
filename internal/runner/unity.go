package runner

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type UnityAdapter struct{}

func (u UnityAdapter) Build(request BuildRequest) (result BuildResult, err error) {
	result.ID = uuid.NewString()
	result.StartedAt = time.Now()

	defer func() {
		result.FinishedAt = time.Now()
		result.Duration = result.FinishedAt.Sub(result.StartedAt)
	}()

	if request.BuildMode == "" {
		err = fmt.Errorf("build mode is required")
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	// Validate the selected Unity build workflow.
	switch request.UnityBuildMethod {
	case "profile":
		if request.BuildProfile == "" {
			err = fmt.Errorf("Unity build profile is required")
			result.Status = BuildError
			SetBuildError(&result, BuildErrorConfiguration, err)
			return result, err
		}

	case "legacy":
		// Legacy workflow uses an executeMethod entry point.

	default:
		result.Status = BuildError
		return result, fmt.Errorf(
			"unsupported Unity build method: %s",
			request.UnityBuildMethod,
		)
	}

	config, err := CreateBuildConfig(request)
	if err != nil {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	// Detect the installed Unity version.
	version, err := DetectUnityVersion(config.EnginePath)
	if err != nil {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorEngine, err)
		return result, err
	}

	result.EngineVersion = fmt.Sprintf(
		"%d.%d.%d%s",
		version.Major,
		version.Minor,
		version.Patch,
		version.Suffix,
	)

	var args []string

	switch request.UnityBuildMethod {
	case "profile":
		args = []string{
			"-batchmode",
			"-quit",
			"-projectPath", config.ProjectPath,
			"-activeBuildProfile", request.BuildProfile,
			"-build", config.OutputPath,
		}

	case "legacy":
		target, targetErr := unityBuildTarget(request.Platform)
		if targetErr != nil {
			result.Status = BuildError
			SetBuildError(&result, BuildErrorConfiguration, targetErr)
			return result, targetErr
		}

		args = []string{
			"-batchmode",
			"-quit",
			"-projectPath", config.ProjectPath,
			"-buildTarget", target,
			"-executeMethod", "GameForgeBuild.PerformBuild",
			"-gameforgeOutput", config.OutputPath,
			"-gameforgeBuildMode", request.BuildMode,
		}
	}

	commandResult, commandErr := RunCommand(
		config.EnginePath,
		args...,
	)

	result.Output = commandResult.Output
	result.ExitCode = commandResult.ExitCode
	result.Started = commandResult.Started

	if !commandResult.Started {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorEngine, commandErr)
		return result, commandErr
	}

	if commandErr != nil {
		result.Status = BuildFailed
		SetBuildError(&result, BuildErrorExecution, commandErr)
		return result, commandErr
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

func unityBuildTarget(platform string) (string, error) {
	switch strings.ToLower(platform) {
	case "windows":
		return "StandaloneWindows64", nil
	case "linux":
		return "StandaloneLinux64", nil
	case "macos":
		return "StandaloneOSX", nil
	default:
		return "", fmt.Errorf("unsupported Unity platform: %s", platform)
	}
}
