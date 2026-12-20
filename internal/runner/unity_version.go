package runner

import (
	"fmt"
	"regexp"
	"strings"
)

type UnityVersion struct {
	Major  int
	Minor  int
	Patch  int
	Suffix string
}

func DetectUnityVersion(enginePath string) (UnityVersion, error) {
	result, err := RunCommand(enginePath, "-version")
	if err != nil {
		return UnityVersion{}, fmt.Errorf("failed to detect Unity version: %w", err)
	}

	re := regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)([a-zA-Z]\d+)?`)
	match := re.FindStringSubmatch(strings.TrimSpace(result.Output))

	if len(match) != 5 {
		return UnityVersion{}, fmt.Errorf("could not parse Unity version: %s", result.Output)
	}

	var version UnityVersion

	fmt.Sscanf(match[1], "%d", &version.Major)
	fmt.Sscanf(match[2], "%d", &version.Minor)
	fmt.Sscanf(match[3], "%d", &version.Patch)

	version.Suffix = match[4]

	return version, nil
}
