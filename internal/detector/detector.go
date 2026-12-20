package detector

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type ProjectInfo struct {
	Engine      string
	ProjectPath string
	ProjectFile string
}

func dirExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {

		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return info.IsDir(), nil
}

func hasProjectFile(path string, filename string) (bool, error) {

	fullpath := filepath.Join(path, filename)
	fileInfo, err := os.Stat(fullpath)

	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}

	return fileInfo.Mode().IsRegular(), nil

}

func DetectEngine(path string) (ProjectInfo, error) {
	exist, err := dirExists(path)
	if err != nil {
		return ProjectInfo{}, err
	}

	if !exist {
		return ProjectInfo{}, fmt.Errorf("Invalid project path: %s", path)
	}

	isGodot, err := hasProjectFile(path, "project.godot")
	if err != nil {
		return ProjectInfo{}, err
	}

	if isGodot {
		return ProjectInfo{
			Engine:      "Godot",
			ProjectPath: path,
			ProjectFile: "project.godot",
		}, nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return ProjectInfo{}, err
	}

	assetDirDetected := false
	projectSettingsDirFound := false

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() && (name == "Assets") {
			assetDirDetected = true
		}

		if entry.IsDir() && (name == "ProjectSettings") {
			projectSettingsDirFound = true
		}
	}

	if assetDirDetected && projectSettingsDirFound {
		return ProjectInfo{
			Engine:      "Unity",
			ProjectPath: path,
			ProjectFile: "",
		}, nil
	}

	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasSuffix(name, ".uproject") {
			return ProjectInfo{
				Engine:      "Unreal",
				ProjectPath: path,
				ProjectFile: name,
			}, nil
		}
	}

	return ProjectInfo{
		Engine:      "Unknown",
		ProjectPath: path,
		ProjectFile: "",
	}, nil
}
