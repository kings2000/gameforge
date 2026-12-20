package runner

import "testing"

func TestDetectGodotVersion(t *testing.T) {

	enginePath :=
		"F:\\GodotProject\\Engine\\Godot_v4.7.2-stable_mono_win64\\Godot_v4.7.2-stable_mono_win64.exe"

	version, err := DetectGodotVersion(enginePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Godot Engine Version: %s", version)

	if version == "" {
		t.Fatal("expected Godot version")
	}
}
