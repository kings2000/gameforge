package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kings2000/gameforge/internal/detector"
)

type UnrealVersion struct {
	MajorVersion int `json:"MajorVersion"`
	MinorVersion int `json:"MinorVersion"`
	PatchVersion int `json:"PatchVersion"`
}

type UnrealAdapter struct{}

func unrealBuildConfiguration(buildMode string) (string, error) {
	switch strings.ToLower(buildMode) {
	case "development":
		return "Development", nil
	case "shipping":
		return "Shipping", nil
	case "debug":
		return "DebugGame", nil
	default:
		return "", fmt.Errorf(
			"unsupported Unreal build mode: %s",
			buildMode,
		)
	}
}

func DetectUnrealVersion(enginePath string) (string, error) {
	// RunUAT.bat is located at:
	// Engine/Build/BatchFiles/RunUAT.bat

	engineDir := filepath.Dir(
		filepath.Dir(
			filepath.Dir(enginePath),
		),
	)

	versionPath := filepath.Join(
		engineDir,
		"Build",
		"Build.version",
	)

	data, err := os.ReadFile(versionPath)
	if err != nil {
		return "", fmt.Errorf("failed to read Unreal version: %w", err)
	}

	var version UnrealVersion

	if err := json.Unmarshal(data, &version); err != nil {
		return "", fmt.Errorf("failed to parse Unreal version: %w", err)
	}

	return fmt.Sprintf(
		"%d.%d.%d",
		version.MajorVersion,
		version.MinorVersion,
		version.PatchVersion,
	), nil
}

func (u UnrealAdapter) Build(request BuildRequest) (result BuildResult, err error) {
	result.ID = uuid.NewString()
	result.StartedAt = time.Now()

	defer func() {
		result.FinishedAt = time.Now()
		result.Duration = result.FinishedAt.Sub(result.StartedAt)
	}()

	configuration, err := unrealBuildConfiguration(request.BuildMode)
	if err != nil {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	// 2. Detect and validate Unreal project
	projectInfo, err := detector.DetectEngine(request.ProjectPath)
	if err != nil {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	if projectInfo.Engine != "Unreal" {
		err = fmt.Errorf("project is not an Unreal project")
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	uprojectPath := filepath.Join(
		projectInfo.ProjectPath,
		projectInfo.ProjectFile,
	)

	engineVersion, err := DetectUnrealVersion(request.EnginePath)
	if err != nil {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorEngine, err)
		return result, err
	}

	result.EngineVersion = engineVersion

	unrealOutputPath, err := PrepareUnrealOutputPath(request)
	if err != nil {
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	args := []string{
		"BuildCookRun",
		"-project=" + uprojectPath,
		"-noP4",
		"-platform=Win64",
		"-clientconfig=" + configuration,
		"-build",
		"-cook",
		"-stage",
		"-pak",
		"-archive",
		"-archivedirectory=" + unrealOutputPath,
	}

	info, err := os.Stat(request.EnginePath)
	if err != nil {
		result.Status = BuildError
		err = fmt.Errorf("Unreal Automation Tool not found: %w", err)
		SetBuildError(&result, BuildErrorEngine, err)
		return result, err
	}

	if info.IsDir() {
		err = fmt.Errorf("Unreal Automation Tool path is a directory")
		result.Status = BuildError
		SetBuildError(&result, BuildErrorEngine, err)
		return result, err
	}

	commandResult, commandErr := RunBatchCommand(
		request.EnginePath,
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

	projectName := strings.TrimSuffix(
		projectInfo.ProjectFile,
		filepath.Ext(projectInfo.ProjectFile),
	)

	artifact, size, err := VerifyUnrealArtifact(
		unrealOutputPath,
		projectName,
	)

	if err != nil {
		result.Status = BuildFailed
		SetBuildError(&result, BuildErrorArtifact, err)
		return result, err
	}

	result.Artifact = artifact
	result.ArtifactSize = size
	result.Status = BuildSuccess

	return result, nil
}

func PrepareUnrealOutputPath(request BuildRequest) (string, error) {
	gameName := filepath.Base(filepath.Clean(request.ProjectPath))

	platformDir := filepath.Join(
		request.OutputPath,
		strings.ToLower(request.Platform),
	)

	outputDir := filepath.Join(platformDir, gameName)

	if err := os.RemoveAll(outputDir); err != nil {
		return "", fmt.Errorf("failed to clean Unreal output directory: %w", err)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create Unreal output directory: %w", err)
	}

	return outputDir, nil
}

func VerifyUnrealArtifact(outputDir string, projectName string) (string, int64, error) {
	info, err := os.Stat(outputDir)
	if err != nil {
		return "", 0, fmt.Errorf("Unreal output directory not found: %w", err)
	}

	if !info.IsDir() {
		return "", 0, fmt.Errorf("Unreal output path is not a directory: %s", outputDir)
	}

	expectedExe := projectName + ".exe"
	var artifactPath string
	var artifactSize int64

	err = filepath.WalkDir(outputDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			return nil
		}

		if !strings.EqualFold(entry.Name(), expectedExe) {
			return nil
		}

		fileInfo, err := entry.Info()
		if err != nil {
			return err
		}

		if !fileInfo.Mode().IsRegular() || fileInfo.Size() == 0 {
			return fmt.Errorf("Unreal executable is invalid: %s", path)
		}

		artifactPath = path
		artifactSize = fileInfo.Size()

		return filepath.SkipAll
	})

	if err != nil {
		return "", 0, fmt.Errorf("failed to verify Unreal artifact: %w", err)
	}

	if artifactPath == "" {
		return "", 0, fmt.Errorf(
			"packaged executable %s not found in: %s",
			expectedExe,
			outputDir,
		)
	}

	return artifactPath, artifactSize, nil
}
