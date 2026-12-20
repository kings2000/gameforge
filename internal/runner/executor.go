package runner

import "github.com/google/uuid"

type StreamingBuildAdapter interface {
	BuildStreaming(
		request BuildRequest,
		onOutput func(string),
	) (BuildResult, error)
}

func ExecuteBuild(request BuildRequest) (BuildResult, error) {
	adapter, err := NewAdapter(request.Engine)
	if err != nil {
		return BuildResult{
			Status: BuildError,
		}, err
	}

	return adapter.Build(request)
}

func ExecuteBuildStreaming(request BuildRequest, onOutput func(string)) (BuildResult, error) {
	adapter, err := NewAdapter(request.Engine)
	if err != nil {
		result := BuildResult{
			ID:     uuid.NewString(),
			Status: BuildError,
		}

		SetBuildError(&result, BuildErrorConfiguration, err)
		return result, err
	}

	streamingAdapter, ok := adapter.(StreamingBuildAdapter)
	if !ok {
		return adapter.Build(request)
	}

	result, err := streamingAdapter.BuildStreaming(request, onOutput)

	if err != nil && result.ErrorInfo == nil {
		errorType := BuildErrorExecution

		if !result.Started {
			errorType = BuildErrorEngine
		}

		SetBuildError(&result, errorType, err)
	}

	return result, err
}
