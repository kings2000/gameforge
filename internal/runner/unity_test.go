package runner

import "testing"

func TestUnityBuildTarget(t *testing.T) {
	tests := []struct {
		platform string
		expected string
		wantErr  bool
	}{
		{"windows", "StandaloneWindows64", false},
		{"linux", "StandaloneLinux64", false},
		{"macos", "StandaloneOSX", false},
		{"android", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.platform, func(t *testing.T) {
			target, err := unityBuildTarget(tt.platform)

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}

			if target != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, target)
			}
		})
	}
}
