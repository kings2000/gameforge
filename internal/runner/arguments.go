package runner

import "strings"

func ResolveArguments(request BuildRequest) []string {
	replacer := strings.NewReplacer(
		"{project}", request.ProjectPath,
		"{platform}", request.Platform,
		"{build_mode}", request.BuildMode,
		"{preset}", request.Preset,
		"{output}", request.OutputPath,
	)

	resolved := make([]string, len(request.Arguments))

	for i, arg := range request.Arguments {
		resolved[i] = replacer.Replace(arg)
	}

	return resolved
}
