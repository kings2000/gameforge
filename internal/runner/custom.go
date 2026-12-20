package runner

import (
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
)

type CustomAdapter struct{}

func (c CustomAdapter) Build(request BuildRequest) (result BuildResult, err error) {
	result.ID = uuid.NewString()
	result.StartedAt = time.Now()

	defer func() {
		result.FinishedAt = time.Now()
		result.Duration = result.FinishedAt.Sub(result.StartedAt)
	}()

	if request.EnginePath == "" {
		err = fmt.Errorf("custom engine executable path is required")
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	if len(request.Arguments) == 0 {
		err = fmt.Errorf("custom engine build arguments are required")
		result.Status = BuildError
		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	info, err := os.Stat(request.EnginePath)
	if err != nil || info.IsDir() {
		err = fmt.Errorf("invalid custom engine executable: %s", request.EnginePath)
		result.Status = BuildError
		SetBuildError(&result, BuildErrorEngine, err)
		return result, err
	}

	commandResult, commandErr := RunCommand(
		request.EnginePath,
		ResolveArguments(request)...,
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

	result.Status = BuildSuccess

	return result, nil
}
