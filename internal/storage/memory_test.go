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

func TestMemoryRepositoryListSorting(t *testing.T) {
	repo := NewMemoryRepository()

	now := time.Now()

	testJobs := []job.BuildJob{
		{
			ID:        "job-1",
			Engine:    "Unity",
			Platform:  "Windows",
			CreatedAt: now.Add(-3 * time.Hour),
			UpdatedAt: now.Add(-1 * time.Hour),
		},
		{
			ID:        "job-2",
			Engine:    "Godot",
			Platform:  "Linux",
			CreatedAt: now.Add(-1 * time.Hour),
			UpdatedAt: now.Add(-3 * time.Hour),
		},
		{
			ID:        "job-3",
			Engine:    "Unreal",
			Platform:  "Android",
			CreatedAt: now.Add(-2 * time.Hour),
			UpdatedAt: now.Add(-2 * time.Hour),
		},
	}

	for _, buildJob := range testJobs {
		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name     string
		sortBy   string
		order    string
		expected []string
	}{
		{
			name:     "created ascending",
			sortBy:   "created_at",
			order:    "asc",
			expected: []string{"job-1", "job-3", "job-2"},
		},
		{
			name:     "created descending",
			sortBy:   "created_at",
			order:    "desc",
			expected: []string{"job-2", "job-3", "job-1"},
		},
		{
			name:     "engine ascending",
			sortBy:   "engine",
			order:    "asc",
			expected: []string{"job-2", "job-1", "job-3"},
		},
		{
			name:     "platform ascending",
			sortBy:   "platform",
			order:    "asc",
			expected: []string{"job-3", "job-2", "job-1"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := repo.List(test.sortBy, test.order)
			if err != nil {
				t.Fatal(err)
			}

			for i, expectedID := range test.expected {
				if result[i].ID != expectedID {
					t.Errorf(
						"position %d: expected %s, got %s",
						i,
						expectedID,
						result[i].ID,
					)
				}
			}
		})
	}
}

func TestMemoryRepositoryListInvalidSorting(t *testing.T) {
	repo := NewMemoryRepository()

	tests := []struct {
		name   string
		sortBy string
		order  string
	}{
		{
			name:   "invalid sort field",
			sortBy: "invalid_field",
			order:  "asc",
		},
		{
			name:   "invalid sort order",
			sortBy: "created_at",
			order:  "random",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := repo.List(test.sortBy, test.order)

			if err == nil {
				t.Fatal("expected an error but got nil")
			}
		})
	}
}
