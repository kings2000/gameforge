package runner

import (
	"reflect"
	"testing"
)

func TestResolveArguments(t *testing.T) {
	request := BuildRequest{
		ProjectPath: "F:\\GodotProject\\Projects\\deep-test",
		Platform:    "Windows",
		BuildMode:   "Release",
		Preset:      "Windows Desktop",
		OutputPath:  "F:\\GodotProject\\Projects\\deep-test\\build\\LastLight.exe",
		Arguments: []string{
			"--project", "{project}",
			"--platform", "{platform}",
			"--mode", "{build_mode}",
			"--preset", "{preset}",
			"--output", "{output}",
		},
	}

	expected := []string{
		"--project", "F:\\GodotProject\\Projects\\deep-test",
		"--platform", "Windows",
		"--mode", "Release",
		"--preset", "Windows Desktop",
		"--output", "F:\\GodotProject\\Projects\\deep-test\\build\\LastLight.exe",
	}

	result := ResolveArguments(request)

	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %v, got %v", expected, result)
	}
}
