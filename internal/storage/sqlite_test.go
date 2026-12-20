package storage

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/kings2000/gameforge/internal/job"
	"github.com/kings2000/gameforge/internal/runner"
)

func TestSQLiteRepositoryPersistence(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "gameforge.db")

	repo, err := NewSQLiteRepository(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().Truncate(time.Nanosecond)

	original := job.BuildJob{
		ID:        "test-job",
		Status:    runner.BuildSuccess,
		Error:     "",
		CreatedAt: now,
		UpdatedAt: now,
		Result: &runner.BuildResult{
			Status: runner.BuildSuccess,
			Output: "Build completed successfully",
		},
	}

	if err := repo.Create(original); err != nil {
		t.Fatal(err)
	}

	if err := repo.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopen the same database.
	repo, err = NewSQLiteRepository(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()

	saved, err := repo.Get(original.ID)
	if err != nil {
		t.Fatal(err)
	}

	if saved.ID != original.ID {
		t.Fatal("job ID does not match")
	}

	if saved.Status != original.Status {
		t.Fatal("job status does not match")
	}

	if saved.Result == nil || saved.Result.Output != original.Result.Output {
		t.Fatal("build result was not persisted correctly")
	}
}

func TestSQLiteRepositoryLogs(t *testing.T) {
	repo, err := NewSQLiteRepository(":memory:")

	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	defer repo.Close()

	buildJob := job.BuildJob{
		ID:        "test-job-1",
		Status:    runner.BuildQueued,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := repo.Create(buildJob); err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	if err := repo.AppendLog(buildJob.ID, "Build started\n"); err != nil {
		t.Fatalf("failed to append first log: %v", err)
	}

	if err := repo.AppendLog(buildJob.ID, "Compiling...\n"); err != nil {
		t.Fatalf("failed to append second log: %v", err)
	}

	logs, err := repo.GetLogs(buildJob.ID)
	if err != nil {
		t.Fatalf("failed to get logs: %v", err)
	}

	expected := "Build started\nCompiling...\n"

	if logs != expected {
		t.Errorf("unexpected logs:\n got: %q\nwant: %q", logs, expected)
	}

	// Test a job that doesn't exist.
	_, err = repo.GetLogs("missing-job")

	if !errors.Is(err, ErrJobNotFound) {
		t.Errorf("expected ErrJobNotFound, got: %v", err)
	}

}
