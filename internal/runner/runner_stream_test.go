package runner

import (
	"strings"
	"testing"
)

func TestRunCommandStreaming(t *testing.T) {
	var received strings.Builder

	result, err := RunCommandStreaming(
		"cmd.exe",
		func(output string) {
			received.WriteString(output)
		},
		"/C",
		"echo GameForge streaming test",
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Started {
		t.Fatal("command did not start")
	}

	if result.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", result.ExitCode)
	}

	if !strings.Contains(received.String(), "GameForge streaming test") {
		t.Fatalf("streamed output missing expected text: %s", received.String())
	}

	if !strings.Contains(result.Output, "GameForge streaming test") {
		t.Fatalf("final output missing expected text: %s", result.Output)
	}
}
