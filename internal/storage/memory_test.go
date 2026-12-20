package storage

import (
	"testing"
	"time"

	"github.com/kings2000/gameforge/internal/job"
	"github.com/kings2000/gameforge/internal/runner"
)

func TestMemoryRepository(t *testing.T) {
	repo := NewMemoryRepository()

	original := job.BuildJob{
		ID:        "test-job",
		Status:    runner.BuildStatus("queued"),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := repo.Create(original); err != nil {
		t.Fatal(err)
	}

	saved, err := repo.Get(original.ID)
	if err != nil {
		t.Fatal(err)
	}

	if saved.ID != original.ID {
		t.Fatal("job ID does not match")
	}

	saved.Status = runner.BuildSuccess

	if err := repo.Update(saved); err != nil {
		t.Fatal(err)
	}

	updated, err := repo.Get(original.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Status != runner.BuildSuccess {
		t.Fatal("job status was not updated")
	}
}
