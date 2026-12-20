package runner

import (
	"fmt"
	"strings"
)

type EngineAdapter interface {
	Build(request BuildRequest) (BuildResult, error)
}

func NewAdapter(engine string) (EngineAdapter, error) {
	switch strings.ToLower(strings.TrimSpace(engine)) {
	case "godot":
		return GodotAdapter{}, nil
	case "custom":
		return CustomAdapter{}, nil
	case "unity":
		return UnityAdapter{}, nil
	case "unreal":
		return UnrealAdapter{}, nil
	default:
		return nil, fmt.Errorf("unsupported engine: %s", engine)
	}
}
