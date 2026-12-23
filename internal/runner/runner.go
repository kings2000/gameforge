package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type BuildStatus string
type BuildErrorType string

type CommandResult struct {
	Output   string `json:"output"`
	ExitCode int    `json:"exit_code"`
	Started  bool   `json:"started"`
}

type BuildErrorInfo struct {
	Type    BuildErrorType `json:"type"`
	Message string         `json:"message"`
}

const (
	BuildErrorConfiguration BuildErrorType = "configuration"
	BuildErrorEngine        BuildErrorType = "engine"
	BuildErrorExecution     BuildErrorType = "execution"
	BuildErrorArtifact      BuildErrorType = "artifact"
	BuildErrorInternal      BuildErrorType = "internal"
)

type BuildConfig struct {
	EnginePath  string   `json:"engine_path"`
	ProjectPath string   `json:"project_path"`
	Preset      string   `json:"preset"`
	OutputPath  string   `json:"output_path"`
	Arguments   []string `json:"arguments"`
}

type BuildRequest struct {
	ProjectPath      string   `json:"project_path"`
	ProjectFile      string   `json:"project_file"`
	EnginePath       string   `json:"engine_path"`
	Engine           string   `json:"engine"`
	Platform         string   `json:"platform"`
	BuildMode        string   `json:"build_mode"`
	Preset           string   `json:"preset"`
	OutputPath       string   `json:"output_path"`
	Arguments        []string `json:"arguments"`
	UnityBuildMethod string   `json:"unity_build_method"`
	BuildProfile     string   `json:"build_profile"`
}

type BuildResult struct {
	ID            string          `json:"id"`
	Status        BuildStatus     `json:"status"`
	Output        string          `json:"output"`
	ExitCode      int             `json:"exit_code"`
	Started       bool            `json:"started"`
	Artifact      string          `json:"artifact"`
	ArtifactSize  int64           `json:"artifact_size"`
	StartedAt     time.Time       `json:"started_at"`
	FinishedAt    time.Time       `json:"finished_at"`
	Duration      time.Duration   `json:"duration"`
	EngineVersion string          `json:"engine_version"`
	ErrorInfo     *BuildErrorInfo `json:"error_info,omitempty"`
}

type streamOutputWriter struct {
	mu       sync.Mutex
	output   strings.Builder
	onOutput func(string)
}

const (
	BuildSuccess BuildStatus = "success"
	BuildFailed  BuildStatus = "failed"
	BuildError   BuildStatus = "error"
	BuildQueued  BuildStatus = "queued"
)

func RunCommand(name string, args ...string) (CommandResult, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()

	result := CommandResult{
		Output:  string(output),
		Started: true,
	}

	var exitErr *exec.ExitError

	if errors.As(err, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
	} else if err != nil {
		result.Started = false
	}

	return result, err
}

func (w *streamOutputWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	n, err := w.output.Write(p)

	if w.onOutput != nil {
		w.onOutput(string(p[:n]))
	}

	return n, err
}

func (w *streamOutputWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.output.String()
}

func RunCommandStreaming(
	name string,
	onOutput func(string),
	args ...string,
) (CommandResult, error) {
	cmd := exec.Command(name, args...)

	output := &streamOutputWriter{
		onOutput: onOutput,
	}

	// Capture both standard output and standard error.
	cmd.Stdout = output
	cmd.Stderr = output

	result := CommandResult{}

	if err := cmd.Start(); err != nil {
		return result, err
	}

	result.Started = true

	err := cmd.Wait()

	result.Output = output.String()

	if err != nil {
		var exitErr *exec.ExitError

		if errors.As(err, &exitErr) {
			result.ExitCode = exitErr.ExitCode()
		}
	}

	return result, err
}

func RunBatchCommand(batchPath string, args ...string) (CommandResult, error) {
	if runtime.GOOS != "windows" {
		return CommandResult{}, fmt.Errorf(
			"batch files are only supported on Windows",
		)
	}

	commandArgs := append(
		[]string{"/C", "call", batchPath},
		args...,
	)

	return RunCommand("cmd.exe", commandArgs...)
}

func RunCommandWithEnv(name string, env []string, args ...string) (CommandResult, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), env...)

	output, err := cmd.CombinedOutput()

	result := CommandResult{
		Output:  string(output),
		Started: true,
	}

	if err != nil {
		var exitErr *exec.ExitError

		if errors.As(err, &exitErr) {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.Started = false
		}
	}

	return result, err
}

func RunBuild(request BuildRequest) (BuildResult, error) {
	result := BuildResult{
		ID: uuid.NewString(),
	}

	config, err := CreateBuildConfig(request)
	if err != nil {
		result.Status = BuildError
		result.ErrorInfo = &BuildErrorInfo{
			Type:    BuildErrorConfiguration,
			Message: err.Error(),
		}
		return result, err
	}

	args := []string{
		"--headless",
		"--path",
		config.ProjectPath,
		"--export-release",
		config.Preset,
		config.OutputPath,
	}

	args = append(args, config.Arguments...)

	result.StartedAt = time.Now()

	commandResult, err := RunCommand(config.EnginePath, args...)

	result.Output = commandResult.Output
	result.ExitCode = commandResult.ExitCode
	result.Started = commandResult.Started

	if !commandResult.Started {
		result.Status = BuildError
		result.ErrorInfo = &BuildErrorInfo{
			Type:    BuildErrorEngine,
			Message: err.Error(),
		}
		return result, err
	}

	if err != nil {
		result.Status = BuildFailed
		result.ErrorInfo = &BuildErrorInfo{
			Type:    BuildErrorExecution,
			Message: err.Error(),
		}
		return result, err
	}

	artifactSize, artifactErr := VerifyArtifact(config.OutputPath)

	if artifactErr != nil {
		result.Status = BuildFailed
		SetBuildError(&result, BuildErrorArtifact, artifactErr)
		return result, artifactErr
	}

	result.Status = BuildSuccess
	result.Artifact = config.OutputPath
	result.ArtifactSize = artifactSize
	result.FinishedAt = time.Now()
	result.Duration = result.FinishedAt.Sub(result.StartedAt)

	return result, nil
}

func CreateBuildConfig(request BuildRequest) (BuildConfig, error) {

	if err := ValidateBuildrequest(request); err != nil {
		return BuildConfig{}, err
	}

	outputPath, err := PrepareOutputPath(request)
	if err != nil {
		return BuildConfig{}, err
	}

	return BuildConfig{
		EnginePath:  request.EnginePath,
		ProjectPath: request.ProjectPath,
		Preset:      request.Preset,
		OutputPath:  outputPath,
	}, nil
}

func ValidateBuildrequest(request BuildRequest) error {
	if request.ProjectPath == "" {
		return fmt.Errorf("Project path is required")
	}

	if request.EnginePath == "" {
		return fmt.Errorf("Engine path is required")
	}

	if request.Engine == "" {
		return fmt.Errorf("EnginePath path is required")
	}

	if request.Platform == "" {
		return fmt.Errorf("Build Platform is required")
	}

	if request.OutputPath == "" {
		return fmt.Errorf("OutputPath is required")
	}

	return nil
}

func SetBuildError(
	result *BuildResult,
	errorType BuildErrorType,
	err error,
) {
	if err == nil {
		return
	}

	result.ErrorInfo = &BuildErrorInfo{
		Type:    errorType,
		Message: err.Error(),
	}
}
