package storage

import (
	"errors"
	"maps"
	"slices"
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

func (m *MemoryRepository) List() ([]job.BuildJob, error) {

	m.mu.RLock()
	defer m.mu.RUnlock()

	items := slices.Collect(maps.Values(m.jobs))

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

func (m *MemoryRepository) Save(artifact runner.Artifact) error {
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

func (m *MemoryRepository) ListByBuild(buildID string) ([]runner.Artifact, error) {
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
