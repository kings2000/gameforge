package runner

import "testing"

func TestDetectUnityVersion(t *testing.T) {
	version, err := DetectUnityVersion(
		`c:\Program Files\Unity\Hub\Editor\6000.3.14f1\Editor\Unity.exe`,
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Logf(
		"Detected Unity version: %d.%d.%d",
		version.Major,
		version.Minor,
		version.Patch,
	)
}
