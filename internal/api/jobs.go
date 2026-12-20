package api

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kings2000/gameforge/internal/job"
	"github.com/kings2000/gameforge/internal/runner"
	"github.com/kings2000/gameforge/internal/storage"
)

type BuildJob struct {
	ID        string
	Status    runner.BuildStatus
	Result    *runner.BuildResult
	Error     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type JobManager struct {
	repo      storage.JobRepository
	artifacts storage.ArtifactRepository

	sem chan struct{}

	subscribers map[string][]chan string
	subMu       sync.Mutex
}

func NewJobManager(
	repo storage.JobRepository,
	artifacts storage.ArtifactRepository,
) *JobManager {
	return &JobManager{
		repo:        repo,
		artifacts:   artifacts,
		sem:         make(chan struct{}, 2),
		subscribers: make(map[string][]chan string),
	}
}

func (m *JobManager) Create(request runner.BuildRequest) (*job.BuildJob, error) {
	buildJob := job.BuildJob{
		ID:        uuid.NewString(),
		Status:    runner.BuildStatus("queued"),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := m.repo.Create(buildJob); err != nil {
		return nil, err
	}

	go m.execute(buildJob.ID, request)

	return &buildJob, nil
}

func (m *JobManager) Get(id string) (job.BuildJob, error) {
	return m.repo.Get(id)
}

func (m *JobManager) execute(id string, request runner.BuildRequest) {
	m.sem <- struct{}{}
	defer func() {
		<-m.sem
	}()

	defer m.CloseLogSubscribers(id)

	buildJob, err := m.repo.Get(id)
	if err != nil {
		return
	}

	buildJob.Status = runner.BuildStatus("running")
	buildJob.UpdatedAt = time.Now()

	if err := m.repo.Update(buildJob); err != nil {
		return
	}

	var logErr error
	result, buildErr := runner.ExecuteBuildStreaming(request, func(output string) {
		if appendErr := m.AppendAndPublishLog(id, output); appendErr != nil && logErr == nil {
			logErr = appendErr
		}
	})

	if buildErr == nil && logErr != nil {
		buildErr = fmt.Errorf("failed to save build logs: %w", logErr)
		result.Status = runner.BuildError
		runner.SetBuildError(&result, runner.BuildErrorInternal, buildErr)
	}

	if buildErr != nil {
		if result.ErrorInfo == nil {
			errorType := runner.BuildErrorExecution

			if !result.Started {
				errorType = runner.BuildErrorEngine
			}

			runner.SetBuildError(&result, errorType, buildErr)
		}

		if result.Status == "" || result.Status == runner.BuildSuccess {
			result.Status = runner.BuildFailed
		}
	}

	if buildErr == nil {
		if err := m.registerArtifact(buildJob, request, result); err != nil {
			buildErr = fmt.Errorf("register build artifact: %w", err)
			result.Status = runner.BuildError
			runner.SetBuildError(&result, runner.BuildErrorInternal, buildErr)
		}
	}

	buildJob, err = m.repo.Get(id)
	if err != nil {
		return
	}

	buildJob.UpdatedAt = time.Now()
	buildJob.Result = &result
	buildJob.Status = result.Status
	buildJob.Result = &result
	buildJob.Status = result.Status

	if buildErr != nil {
		buildJob.Error = buildErr.Error()
	} else {
		buildJob.Error = ""
	}

	_ = m.repo.Update(buildJob)
}

func (m *JobManager) List() ([]job.BuildJob, error) {
	return m.repo.List()
}

func (m *JobManager) GetLogs(id string) (string, error) {
	return m.repo.GetLogs(id)
}

func (m *JobManager) SubscribeLogs(id string) chan string {
	ch := make(chan string, 100)

	m.subMu.Lock()
	defer m.subMu.Unlock()

	m.subscribers[id] = append(m.subscribers[id], ch)

	return ch
}

func (m *JobManager) UnsubscribeLogs(id string, ch chan string) {
	m.subMu.Lock()
	defer m.subMu.Unlock()

	subscribers := m.subscribers[id]

	for i, subscriber := range subscribers {
		if subscriber == ch {
			m.subscribers[id] = append(subscribers[:i], subscribers[i+1:]...)
			close(ch)
			break
		}
	}
}

func (m *JobManager) CloseLogSubscribers(id string) {
	m.subMu.Lock()
	defer m.subMu.Unlock()

	for _, ch := range m.subscribers[id] {
		close(ch)
	}

	delete(m.subscribers, id)
}

func (m *JobManager) PublishLog(id string, output string) {
	m.subMu.Lock()
	defer m.subMu.Unlock()

	for _, ch := range m.subscribers[id] {
		select {
		case ch <- output:
		default:
			// Skip chunks if a subscriber is too slow.
		}
	}
}

func (m *JobManager) AppendAndPublishLog(id string, output string) error {
	m.subMu.Lock()
	defer m.subMu.Unlock()

	if err := m.repo.AppendLog(id, output); err != nil {
		return err
	}

	for _, ch := range m.subscribers[id] {
		select {
		case ch <- output:
		default:
			// Skip chunks if a subscriber is too slow.
		}
	}

	return nil
}

func (m *JobManager) SubscribeLogsWithSnapshot(id string) (string, chan string, error) {
	m.subMu.Lock()
	defer m.subMu.Unlock()

	ch := make(chan string, 100)
	m.subscribers[id] = append(m.subscribers[id], ch)

	logs, err := m.repo.GetLogs(id)
	if err != nil {
		subscribers := m.subscribers[id]

		for i, subscriber := range subscribers {
			if subscriber == ch {
				m.subscribers[id] = append(subscribers[:i], subscribers[i+1:]...)
				break
			}
		}

		close(ch)
		return "", nil, err
	}

	return logs, ch, nil
}

func (m *JobManager) registerArtifact(
	buildJob job.BuildJob,
	request runner.BuildRequest,
	result runner.BuildResult,
) error {
	if result.Status != runner.BuildSuccess || result.Artifact == "" {
		return nil
	}

	size, err := runner.VerifyArtifact(result.Artifact)
	if err != nil {
		return fmt.Errorf("verify artifact: %w", err)
	}

	checksum, err := runner.CalculateChecksum(result.Artifact)
	if err != nil {
		return fmt.Errorf("calculate artifact checksum: %w", err)
	}

	artifact := runner.Artifact{
		ID:          uuid.NewString(),
		BuildID:     buildJob.ID,
		ProjectPath: request.ProjectPath,
		Name:        filepath.Base(result.Artifact),
		Path:        result.Artifact,
		Engine:      request.Engine,
		Platform:    request.Platform,
		Size:        size,
		Checksum:    checksum,
		CreatedAt:   time.Now(),
	}

	return m.artifacts.Save(artifact)
}

func (m *JobManager) GetArtifact(id string) (runner.Artifact, error) {
	return m.artifacts.GetArtifact(id)
}

func (m *JobManager) ListBuildArtifacts(buildID string) ([]runner.Artifact, error) {
	return m.artifacts.ListByBuild(buildID)
}
