package runner

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestRunCommand(t *testing.T) {

	tests := []struct {
		name           string
		args           []string
		expectedResult string
		expectedError  bool
	}{
		{
			name:           "Valid Entry Test",
			args:           []string{"/c", "echo GameForge Runner Test"},
			expectedResult: "GameForge Runner Test",
			expectedError:  false,
		},
		{
			name:          "Invalid Entry Test",
			args:          []string{"/c", "do Invalid Test"},
			expectedError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := RunCommand("cmd", tc.args...)
			if err != nil {
				if !tc.expectedError {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			got := strings.TrimSpace(res.Output)
			expected := strings.TrimSpace(tc.expectedResult)

			if got != expected {
				t.Errorf("got %q, want %q", got, expected)
			}
		})

	}

}

func TestRunCommandExitCode(t *testing.T) {
	tests := []struct {
		name              string
		command           string
		args              []string
		exitCode          int
		expectedError     bool
		expectedExitError bool
		expectedStarted   bool
	}{
		{
			name:            "Code 0",
			command:         "cmd",
			args:            []string{"/c", "exit 0"},
			exitCode:        0,
			expectedStarted: true,
		},
		{
			name:              "Code 5",
			command:           "cmd",
			args:              []string{"/c", "exit 5"},
			exitCode:          5,
			expectedError:     true,
			expectedExitError: true,
			expectedStarted:   true,
		},
		{
			name:          "Nonexistent executable",
			command:       "gameforge-nonexistent-executable",
			expectedError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := RunCommand(tc.command, tc.args...)

			if (err != nil) != tc.expectedError {
				t.Fatalf("error = %v, expectedError = %v", err, tc.expectedError)
			}

			var exitErr *exec.ExitError
			isExitError := errors.As(err, &exitErr)

			if isExitError != tc.expectedExitError {
				t.Errorf("isExitError = %v, want %v", isExitError, tc.expectedExitError)
			}

			if res.Started != tc.expectedStarted {
				t.Errorf("Started = %v, want %v", res.Started, tc.expectedStarted)
			}

			if res.Started && res.ExitCode != tc.exitCode {
				t.Errorf("got exit code %d, want %d", res.ExitCode, tc.exitCode)
			}
		})
	}
}

func TestValidateBuildRequest(t *testing.T) {
	tests := []struct {
		name    string
		request BuildRequest
		wantErr bool
	}{
		{
			name: "Valid request",
			request: BuildRequest{
				ProjectPath: `F:\GodotProject\Projects\deep-test`,
				EnginePath:  `F:\GodotProject\Engine\Godot_v4.7.2-stable_win64\Godot_v4.7.2-stable_win64.exe`,
				Engine:      "Godot",
				Platform:    "Windows",
				BuildMode:   "Release",
				Preset:      "Windows Desktop",
				OutputPath:  `F:\GodotProject\Projects\deep-test\build\LastLight.exe`,
			},
			wantErr: false,
		},
		{
			name:    "Missing project path",
			request: BuildRequest{},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateBuildrequest(tc.request)

			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
