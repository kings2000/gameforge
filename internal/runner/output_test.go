package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareOutputPath(t *testing.T) {
	outputDir := t.TempDir()

	request := BuildRequest{
		ProjectPath: `D:\Games\MyGame`,
		OutputPath:  outputDir,
		Platform:    "Windows",
	}

	result, err := PrepareOutputPath(request)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := filepath.Join(outputDir, "windows", "MyGame.exe")

	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}

	if _, err := os.Stat(filepath.Dir(result)); err != nil {
		t.Errorf("expected output directory to exist: %v", err)
	}
}

func TestPrepareOutputPathUnsupportedPlatform(t *testing.T) {
	request := BuildRequest{
		ProjectPath: "MyGame",
		OutputPath:  t.TempDir(),
		Platform:    "PlayStation",
	}

	_, err := PrepareOutputPath(request)
	if err == nil {
		t.Fatal("expected an error for unsupported platform")
	}
}
