package storage

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/kings2000/gameforge/internal/job"
	"github.com/kings2000/gameforge/internal/runner"
)

var ErrJobNotFound = errors.New("build job not found")

type MemoryRepository struct {
	mu        sync.RWMutex
	jobs      map[string]job.BuildJob
	logs      map[string]string
	artifacts map[string]runner.Artifact
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		jobs:      make(map[string]job.BuildJob),
		logs:      make(map[string]string),
		artifacts: make(map[string]runner.Artifact),
	}
}

func (m *MemoryRepository) Create(buildJob job.BuildJob) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.jobs[buildJob.ID]; exists {
		return errors.New("build job already exists")
	}

	m.jobs[buildJob.ID] = buildJob
	return nil
}

func (m *MemoryRepository) Get(id string) (job.BuildJob, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	buildJob, exists := m.jobs[id]
	if !exists {
		return job.BuildJob{}, ErrJobNotFound
	}

	return buildJob, nil
}

func (m *MemoryRepository) Update(buildJob job.BuildJob) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.jobs[buildJob.ID]; !exists {
		return ErrJobNotFound
	}

	m.jobs[buildJob.ID] = buildJob
	return nil
}

func (m *MemoryRepository) List(sortBy string, order string) ([]job.BuildJob, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if sortBy == "" {
		sortBy = "created_at"
	}

	if order == "" {
		order = "desc"
	}

	order = strings.ToUpper(order)

	if order != "ASC" && order != "DESC" {
		return nil, fmt.Errorf("unsupported sort order: %s", order)
	}

	items := slices.Collect(maps.Values(m.jobs))

	// Validate and compare the selected field.
	switch sortBy {
	case "created_at", "updated_at", "engine", "platform":
	default:
		return nil, fmt.Errorf("unsupported sort field: %s", sortBy)
	}

	slices.SortFunc(items, func(a, b job.BuildJob) int {
		var result int

		switch sortBy {
		case "created_at":
			if a.CreatedAt.Before(b.CreatedAt) {
				result = -1
			} else if a.CreatedAt.After(b.CreatedAt) {
				result = 1
			}

		case "updated_at":
			if a.UpdatedAt.Before(b.UpdatedAt) {
				result = -1
			} else if a.UpdatedAt.After(b.UpdatedAt) {
				result = 1
			}

		case "engine":
			result = strings.Compare(a.Engine, b.Engine)

		case "platform":
			result = strings.Compare(a.Platform, b.Platform)
		}

		if order == "DESC" {
			return -result
		}

		return result
	})

	return items, nil
}

func (m *MemoryRepository) AppendLog(id string, output string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.jobs[id]; !exists {
		return ErrJobNotFound
	}

	m.logs[id] += output
	return nil
}

func (m *MemoryRepository) GetLogs(id string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if _, exists := m.jobs[id]; !exists {
		return "", ErrJobNotFound
	}

	return m.logs[id], nil
}

func (m *MemoryRepository) SaveArtifact(artifact runner.Artifact) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.artifacts[artifact.ID] = artifact
	return nil
}

func (m *MemoryRepository) GetArtifact(id string) (runner.Artifact, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	artifact, exists := m.artifacts[id]
	if !exists {
		return runner.Artifact{}, ErrArtifactNotFound
	}

	return artifact, nil
}

func (m *MemoryRepository) ListArtifactByBuild(buildID string) ([]runner.Artifact, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var artifacts []runner.Artifact

	for _, artifact := range m.artifacts {
		if artifact.BuildID == buildID {
			artifacts = append(artifacts, artifact)
		}
	}

	return artifacts, nil
}

func (m *MemoryRepository) DeleteArtifact(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.artifacts[id]; !exists {
		return ErrArtifactNotFound
	}

	delete(m.artifacts, id)

	return nil
}

func (m *MemoryRepository) ListAllArtifact() ([]runner.Artifact, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	artifacts := make([]runner.Artifact, 0, len(m.artifacts))

	for _, artifact := range m.artifacts {
		artifacts = append(artifacts, artifact)
	}

	return artifacts, nil
}
