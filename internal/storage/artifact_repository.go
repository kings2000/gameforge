package storage

import "github.com/kings2000/gameforge/internal/runner"

type ArtifactRepository interface {
	Save(artifact runner.Artifact) error
	GetArtifact(id string) (runner.Artifact, error)
	ListByBuild(buildID string) ([]runner.Artifact, error)
}
