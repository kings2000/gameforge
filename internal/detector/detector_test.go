package detector

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirExists(t *testing.T) {

	dir := t.TempDir()
	missingDir := filepath.Join(t.TempDir(), "missing")

	tests := []struct {
		name           string
		inputPath      string
		expectedResult bool
	}{
		{name: "Existing directory", inputPath: dir, expectedResult: true},
		{name: "Missing directory", inputPath: missingDir, expectedResult: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exists, err := dirExists(tc.inputPath)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if exists != tc.expectedResult {
				t.Errorf("dirExists(%q) = %v, want %v",
					tc.inputPath, exists, tc.expectedResult)
			}
		})
	}
}

func TestHasProjectFile(t *testing.T) {

	dir := t.TempDir()
	file := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(file, []byte("Hello"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "test"), 0755); err != nil {
		t.Fatalf("failed to create test folder: %v", err)
	}

	tests := []struct {
		name           string
		inputPath      string
		expectedResult bool
	}{
		{name: "Project file exists", inputPath: "test.txt", expectedResult: true},
		{name: "Project file doesn't exist", inputPath: "none.txt", expectedResult: false},
		{name: "Matching path is a directory", inputPath: "test", expectedResult: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exists, err := hasProjectFile(dir, tc.inputPath)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if exists != tc.expectedResult {
				t.Errorf("hasProjectFile(%q, %q) = %v, want %v",
					dir, tc.inputPath, exists, tc.expectedResult)
			}
		})
	}
}

func TestDetectEngine(t *testing.T) {

	//Godot
	godotPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(godotPath, "project.godot"), []byte("Godot"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	//Unity
	unityDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(unityDir, "Assets"), 0755); err != nil {
		t.Fatalf("failed to create test folder: %v", err)
	}
	if err := os.Mkdir(filepath.Join(unityDir, "ProjectSettings"), 0755); err != nil {
		t.Fatalf("failed to create test folder: %v", err)
	}

	//Unreal
	unrealPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(unrealPath, "MyGame.uproject"), []byte("Unreal"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	UnknownPath := t.TempDir()

	tests := []struct {
		name           string
		inputPath      string
		expectedResult string
	}{
		{name: "Godot", inputPath: godotPath, expectedResult: "Godot"},
		{name: "Unity", inputPath: unityDir, expectedResult: "Unity"},
		{name: "Unreal", inputPath: unrealPath, expectedResult: "Unreal"},
		{name: "Unknown", inputPath: UnknownPath, expectedResult: "Unknown"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := DetectEngine(tc.inputPath)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.Engine != tc.expectedResult {
				t.Errorf("detectEngine(%q) = %v, want %v",
					tc.inputPath, result.Engine, tc.expectedResult)
			}
		})
	}

}
