package api

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kings2000/gameforge/internal/job"
	"github.com/kings2000/gameforge/internal/runner"
	"github.com/kings2000/gameforge/internal/storage"
)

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
		Engine:    request.Engine,
		Platform:  request.Platform,
		Status:    runner.BuildQueued,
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

func (m *JobManager) List(sortBy string, order string) ([]job.BuildJob, error) {
	return m.repo.List(sortBy, order)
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

	return m.artifacts.SaveArtifact(artifact)
}

func (m *JobManager) GetArtifact(id string) (runner.Artifact, error) {
	return m.artifacts.GetArtifact(id)
}

func (m *JobManager) ListBuildArtifacts(buildID string) ([]runner.Artifact, error) {
	return m.artifacts.ListArtifactByBuild(buildID)
}

func (m *JobManager) VerifyArtifact(id string) (bool, error) {
	artifact, err := m.artifacts.GetArtifact(id)
	if err != nil {
		return false, err
	}

	checksum, err := runner.CalculateChecksum(artifact.Path)
	if err != nil {
		return false, err
	}

	return checksum == artifact.Checksum, nil
}

func (m *JobManager) DeleteArtifact(id string) error {
	artifact, err := m.artifacts.GetArtifact(id)
	if err != nil {
		return err
	}

	err = os.Remove(artifact.Path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete artifact file: %w", err)
	}

	if err := m.artifacts.DeleteArtifact(id); err != nil {
		return fmt.Errorf("delete artifact metadata: %w", err)
	}

	return nil
}

func (m *JobManager) CleanupArtifacts(olderThan time.Duration) (int, int64, error) {
	artifacts, err := m.artifacts.ListAllArtifact()
	if err != nil {
		return 0, 0, err
	}

	cutoff := time.Now().Add(-olderThan)

	var deletedCount int
	var freedSpace int64

	for _, artifact := range artifacts {
		if artifact.CreatedAt.After(cutoff) {
			continue
		}

		// Validate the path before deleting anything.
		safe, err := isArtifactPathSafe(artifact)
		if err != nil {
			return deletedCount, freedSpace, err
		}

		if !safe {
			continue
		}

		if err := m.DeleteArtifact(artifact.ID); err != nil {
			return deletedCount, freedSpace, err
		}

		deletedCount++
		freedSpace += artifact.Size
	}

	return deletedCount, freedSpace, nil
}

func (m *JobManager) ApplyRetentionPolicy(policy runner.RetentionPolicy) (int, int64, error) {
	artifacts, err := m.artifacts.ListAllArtifact()
	if err != nil {
		return 0, 0, err
	}

	// Sort newest artifacts first.
	sort.Slice(artifacts, func(i, j int) bool {
		return artifacts[i].CreatedAt.After(artifacts[j].CreatedAt)
	})

	// Track the latest artifacts for each project.
	projectCounts := make(map[string]int)
	preservedBuilds := make(map[string]bool)

	for _, id := range policy.PreserveBuildIDs {
		preservedBuilds[id] = true
	}

	cutoff := time.Now().AddDate(0, 0, -policy.MaxAgeDays)

	var deletedCount int
	var freedSpace int64

	for _, artifact := range artifacts {
		projectCounts[artifact.ProjectPath]++

		keepLatest := projectCounts[artifact.ProjectPath] <= policy.KeepLatest
		keepBuild := preservedBuilds[artifact.BuildID]
		olderThanLimit := artifact.CreatedAt.Before(cutoff)

		if keepLatest || keepBuild || !olderThanLimit {
			continue
		}

		safe, err := isArtifactPathSafe(artifact)
		if err != nil {
			return deletedCount, freedSpace, err
		}

		if !safe {
			continue
		}

		if policy.DryRun {
			deletedCount++
			freedSpace += artifact.Size
			continue
		}

		if err := m.DeleteArtifact(artifact.ID); err != nil {
			return deletedCount, freedSpace, err
		}
		deletedCount++
		freedSpace += artifact.Size
	}

	return deletedCount, freedSpace, nil
}

func (m *JobManager) GetSummary() (job.BuildSummary, error) {

	buildJobs, err := m.List("created_at", "desc")
	if err != nil {
		return job.BuildSummary{}, err
	}

	summary := job.BuildSummary{
		Total: len(buildJobs),
	}

	var totalDuration time.Duration
	var completedBuilds int

	for _, buildJob := range buildJobs {
		switch string(buildJob.Status) {
		case "success":
			summary.Success++
		case "failed":
			summary.Failed++
		case "running":
			summary.Running++
		case "queued":
			summary.Queued++
		}

		if buildJob.Result != nil &&
			(buildJob.Status == runner.BuildStatus("success") ||
				buildJob.Status == runner.BuildStatus("failed")) {

			totalDuration += buildJob.Result.Duration
			completedBuilds++
		}

		if buildJob.Result != nil {
			summary.TotalArtifactSize += buildJob.Result.ArtifactSize
		}
	}

	completed := summary.Success + summary.Failed

	if completed > 0 {
		summary.SuccessRate = float64(summary.Success) / float64(completed) * 100
		summary.FailureRate = float64(summary.Failed) / float64(completed) * 100
	}

	if completedBuilds > 0 {
		summary.AverageDuration = totalDuration.Seconds() / float64(completedBuilds)
	}

	return summary, nil
}
