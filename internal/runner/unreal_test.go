package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnrealBuildConfiguration(t *testing.T) {
	tests := []struct {
		mode     string
		expected string
		wantErr  bool
	}{
		{"development", "Development", false},
		{"shipping", "Shipping", false},
		{"debug", "DebugGame", false},
		{"invalid", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			got, err := unrealBuildConfiguration(tt.mode)

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestVerifyUnrealArtifact(t *testing.T) {
	outputDir := t.TempDir()

	exePath := filepath.Join(outputDir, "MyGame.exe")

	err := os.WriteFile(exePath, []byte("fake executable"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	path, size, err := VerifyUnrealArtifact(outputDir, "MyGame")
	if err != nil {
		t.Fatal(err)
	}

	if path != exePath {
		t.Errorf("expected %q, got %q", exePath, path)
	}

	if size == 0 {
		t.Error("expected artifact size greater than zero")
	}
}

func TestDetectUnrealVersion(t *testing.T) {
	enginePath := "D:\\GameDevelopment\\Unreal\\UE_5.7\\Engine\\Build\\BatchFiles\\RunUAT.bat"

	version, err := DetectUnrealVersion(enginePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Unreal Engine Version: %s", version)

	if version == "" {
		t.Fatal("expected Unreal version")
	}
}
