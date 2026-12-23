package api

import (
	"testing"

	"github.com/kings2000/gameforge/internal/job"
	"github.com/kings2000/gameforge/internal/runner"
	"github.com/kings2000/gameforge/internal/storage"
)

func TestBuildSummaryEmpty(t *testing.T) {
	repo := storage.NewMemoryRepository()
	manager := NewJobManager(repo, repo)

	summary, err := manager.GetSummary()
	if err != nil {
		t.Fatal(err)
	}

	if summary.Total != 0 ||
		summary.Success != 0 ||
		summary.Failed != 0 ||
		summary.SuccessRate != 0 ||
		summary.FailureRate != 0 ||
		summary.AverageDuration != 0 ||
		summary.TotalArtifactSize != 0 {

		t.Errorf("expected empty summary, got %+v", summary)
	}
}

func TestBuildSummaryMissingResults(t *testing.T) {
	repo := storage.NewMemoryRepository()
	manager := NewJobManager(repo, repo)

	jobs := []job.BuildJob{
		{
			ID:     "build-1",
			Status: runner.BuildStatus("success"),
		},
		{
			ID:     "build-2",
			Status: runner.BuildStatus("failed"),
		},
	}

	for _, buildJob := range jobs {
		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	summary, err := manager.GetSummary()
	if err != nil {
		t.Fatal(err)
	}

	if summary.Total != 2 {
		t.Errorf("expected total 2, got %d", summary.Total)
	}

	if summary.SuccessRate != 50 || summary.FailureRate != 50 {
		t.Errorf("unexpected rates: success=%f, failure=%f",
			summary.SuccessRate, summary.FailureRate)
	}

	if summary.AverageDuration != 0 {
		t.Errorf("expected average duration 0, got %f",
			summary.AverageDuration)
	}

	if summary.TotalArtifactSize != 0 {
		t.Errorf("expected artifact size 0, got %d",
			summary.TotalArtifactSize)
	}
}
