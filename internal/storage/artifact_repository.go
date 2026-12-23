package storage

import (
	"github.com/kings2000/gameforge/internal/runner"
)

type ArtifactRepository interface {
	SaveArtifact(artifact runner.Artifact) error
	GetArtifact(id string) (runner.Artifact, error)
	ListArtifactByBuild(buildID string) ([]runner.Artifact, error)
	ListAllArtifact() ([]runner.Artifact, error)
	DeleteArtifact(id string) error
}
