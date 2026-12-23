package api

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kings2000/gameforge/internal/job"
	"github.com/kings2000/gameforge/internal/runner"
	"github.com/kings2000/gameforge/internal/storage"
)

func TestBuildHandlerInvalidJSON(t *testing.T) {
	server := NewServer()

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/builds",
		strings.NewReader("{invalid json"),
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

func TestBuildHandlerRejectsUnsupportedEngine(t *testing.T) {
	server := NewServer()

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	body := `{"engine":"unsupported"}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/builds",
		strings.NewReader(body),
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

func TestGetBuildNotFound(t *testing.T) {
	server := NewServer()

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/builds/nonexistent-id",
		nil,
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			response.Code,
		)
	}
}

func TestListBuildsEmpty(t *testing.T) {
	server := NewServer()

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/builds",
		nil,
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	if !strings.Contains(response.Body.String(), `"builds":[]`) {
		t.Fatalf("expected empty builds array, got: %s", response.Body.String())
	}
}

func TestListBuildsCombinedFilters(t *testing.T) {
	repo := storage.NewMemoryRepository()
	server := NewServerWithRepository(repo, repo)

	now := time.Now()

	testJobs := []job.BuildJob{
		{
			ID:        "job-1",
			Engine:    "Unity",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:        "job-2",
			Engine:    "Unity",
			Platform:  "Linux",
			Status:    runner.BuildSuccess,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:        "job-3",
			Engine:    "Godot",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	for _, buildJob := range testJobs {
		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/builds?engine=Unity&platform=Windows",
		nil,
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s",
			http.StatusOK, response.Code, response.Body.String())
	}

	var result BuildListResponse

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if result.Total != 1 {
		t.Fatalf("expected 1 matching build, got %d", result.Total)
	}

	if result.Builds[0].ID != "job-1" {
		t.Fatalf("expected job-1, got %s", result.Builds[0].ID)
	}
}

func TestListBuildsDateRange(t *testing.T) {
	repo := storage.NewMemoryRepository()
	server := NewServerWithRepository(repo, repo)

	testJobs := []job.BuildJob{
		{
			ID:        "job-before",
			Engine:    "Unity",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "job-inside",
			Engine:    "Unity",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "job-after",
			Engine:    "Unity",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC),
			UpdatedAt: time.Now(),
		},
	}

	for _, buildJob := range testJobs {
		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/builds?from=2026-12-20&to=2026-12-22",
		nil,
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s",
			http.StatusOK, response.Code, response.Body.String())
	}

	var result BuildListResponse

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if result.Total != 1 {
		t.Fatalf("expected 1 matching build, got %d", result.Total)
	}

	if result.Builds[0].ID != "job-inside" {
		t.Fatalf("expected job-inside, got %s", result.Builds[0].ID)
	}
}

func TestListBuildsInvalidDates(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "invalid from date",
			url:  "/api/builds?from=invalid",
		},
		{
			name: "invalid to date",
			url:  "/api/builds?to=invalid",
		},
		{
			name: "from date after to date",
			url:  "/api/builds?from=2026-12-23&to=2026-12-20",
		},
		{
			name: "reversed adjacent dates",
			url:  "/api/builds?from=2026-12-22&to=2026-12-21",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := NewServer()

			mux := http.NewServeMux()
			server.RegisterRoutes(mux)

			request := httptest.NewRequest(
				http.MethodGet,
				test.url,
				nil,
			)

			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf(
					"expected status %d, got %d",
					http.StatusBadRequest,
					response.Code,
				)
			}
		})
	}
}

func TestListBuildsPagination(t *testing.T) {
	repo := storage.NewMemoryRepository()
	server := NewServerWithRepository(repo, repo)

	now := time.Now()

	for i := 1; i <= 5; i++ {
		buildJob := job.BuildJob{
			ID:        fmt.Sprintf("job-%d", i),
			Engine:    "Unity",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: now.Add(time.Duration(i) * time.Minute),
			UpdatedAt: now,
		}

		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/builds?limit=2&offset=2",
		nil,
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s",
			http.StatusOK, response.Code, response.Body.String())
	}

	var result BuildListResponse

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if result.Total != 5 {
		t.Fatalf("expected total 5, got %d", result.Total)
	}

	if result.Limit != 2 {
		t.Fatalf("expected limit 2, got %d", result.Limit)
	}

	if result.Offset != 2 {
		t.Fatalf("expected offset 2, got %d", result.Offset)
	}

	if len(result.Builds) != 2 {
		t.Fatalf("expected 2 builds, got %d", len(result.Builds))
	}
}

func TestListBuildsHasMore(t *testing.T) {
	repo := storage.NewMemoryRepository()
	server := NewServerWithRepository(repo, repo)

	now := time.Now()

	for i := 1; i <= 5; i++ {
		buildJob := job.BuildJob{
			ID:        fmt.Sprintf("job-%d", i),
			Engine:    "Unity",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: now.Add(time.Duration(i) * time.Minute),
			UpdatedAt: now,
		}

		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	tests := []struct {
		offset   int
		expected bool
	}{
		{offset: 0, expected: true},
		{offset: 2, expected: true},
		{offset: 4, expected: false},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("offset_%d", test.offset), func(t *testing.T) {
			url := fmt.Sprintf("/api/builds?limit=2&offset=%d", test.offset)

			request := httptest.NewRequest(http.MethodGet, url, nil)
			response := httptest.NewRecorder()

			mux.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d",
					http.StatusOK, response.Code)
			}

			var result BuildListResponse

			if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}

			if result.HasMore != test.expected {
				t.Errorf("expected has_more=%v, got %v",
					test.expected, result.HasMore)
			}
		})
	}
}

func TestListBuildsOffsetBeyondResults(t *testing.T) {
	repo := storage.NewMemoryRepository()
	server := NewServerWithRepository(repo, repo)

	now := time.Now()

	for i := 1; i <= 3; i++ {
		buildJob := job.BuildJob{
			ID:        fmt.Sprintf("job-%d", i),
			Engine:    "Unity",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: now.Add(time.Duration(i) * time.Minute),
			UpdatedAt: now,
		}

		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/builds?limit=2&offset=10",
		nil,
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d",
			http.StatusOK, response.Code)
	}

	var result BuildListResponse

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if len(result.Builds) != 0 {
		t.Fatalf("expected 0 builds, got %d", len(result.Builds))
	}

	if result.Total != 3 {
		t.Fatalf("expected total 3, got %d", result.Total)
	}

	if result.HasMore {
		t.Fatal("expected has_more to be false")
	}
}

func TestListBuildsDefaultLimit(t *testing.T) {
	repo := storage.NewMemoryRepository()
	server := NewServerWithRepository(repo, repo)

	now := time.Now()

	for i := 1; i <= 25; i++ {
		buildJob := job.BuildJob{
			ID:        fmt.Sprintf("job-%d", i),
			Engine:    "Unity",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: now.Add(time.Duration(i) * time.Minute),
			UpdatedAt: now,
		}

		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	request := httptest.NewRequest(http.MethodGet, "/api/builds", nil)
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	var result BuildListResponse

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if result.Limit != 20 {
		t.Fatalf("expected default limit 20, got %d", result.Limit)
	}

	if len(result.Builds) != 20 {
		t.Fatalf("expected 20 builds, got %d", len(result.Builds))
	}

	if !result.HasMore {
		t.Fatal("expected has_more to be true")
	}
}

func TestListBuildsMaximumLimit(t *testing.T) {
	repo := storage.NewMemoryRepository()
	server := NewServerWithRepository(repo, repo)

	now := time.Now()

	for i := 1; i <= 105; i++ {
		buildJob := job.BuildJob{
			ID:        fmt.Sprintf("job-%d", i),
			Engine:    "Unity",
			Platform:  "Windows",
			Status:    runner.BuildSuccess,
			CreatedAt: now.Add(time.Duration(i) * time.Minute),
			UpdatedAt: now,
		}

		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/builds?limit=150",
		nil,
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	var result BuildListResponse

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if result.Limit != 100 {
		t.Fatalf("expected maximum limit 100, got %d", result.Limit)
	}

	if len(result.Builds) != 100 {
		t.Fatalf("expected 100 builds, got %d", len(result.Builds))
	}

	if !result.HasMore {
		t.Fatal("expected has_more to be true")
	}
}

func TestListBuildsInvalidPagination(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "invalid limit",
			url:  "/api/builds?limit=abc",
		},
		{
			name: "zero limit",
			url:  "/api/builds?limit=0",
		},
		{
			name: "negative limit",
			url:  "/api/builds?limit=-1",
		},
		{
			name: "invalid offset",
			url:  "/api/builds?offset=abc",
		},
		{
			name: "negative offset",
			url:  "/api/builds?offset=-1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := NewServer()

			mux := http.NewServeMux()
			server.RegisterRoutes(mux)

			request := httptest.NewRequest(
				http.MethodGet,
				test.url,
				nil,
			)

			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf(
					"expected status %d, got %d",
					http.StatusBadRequest,
					response.Code,
				)
			}
		})
	}
}

func TestListBuildsInvalidSorting(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "invalid sort field",
			url:  "/api/builds?sort=invalid_field",
		},
		{
			name: "invalid sort order",
			url:  "/api/builds?sort=created_at&order=random",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := NewServer()

			mux := http.NewServeMux()
			server.RegisterRoutes(mux)

			request := httptest.NewRequest(http.MethodGet, test.url, nil)
			response := httptest.NewRecorder()

			mux.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d",
					http.StatusBadRequest, response.Code)
			}
		})
	}
}

func TestListBuildsSearch(t *testing.T) {
	repo := storage.NewMemoryRepository()
	server := NewServerWithRepository(repo, repo)

	jobs := []job.BuildJob{
		{
			ID:       "build-unity-001",
			Engine:   "Unity",
			Platform: "Windows",
			Status:   runner.BuildStatus("success"),
		},
		{
			ID:       "build-godot-002",
			Engine:   "Godot",
			Platform: "Linux",
			Status:   runner.BuildStatus("failed"),
		},
		{
			ID:       "build-unreal-003",
			Engine:   "Unreal",
			Platform: "Windows",
			Status:   runner.BuildStatus("success"),
		},
	}

	for _, buildJob := range jobs {
		if err := repo.Create(buildJob); err != nil {
			t.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	tests := []struct {
		name          string
		search        string
		expectedCount int
	}{
		{"search by engine", "unity", 1},
		{"search by platform", "windows", 2},
		{"search by status", "failed", 1},
		{"search by build ID", "godot-002", 1},
		{"case insensitive search", "UNITY", 1},
		{"no matching results", "unknown", 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodGet,
				"/api/builds?search="+test.search,
				nil,
			)

			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
			}

			var result BuildListResponse
			if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}

			if len(result.Builds) != test.expectedCount {
				t.Fatalf(
					"expected %d builds, got %d",
					test.expectedCount,
					len(result.Builds),
				)
			}
		})
	}
}

func TestBuildSummaryStatistics(t *testing.T) {
	repo := storage.NewMemoryRepository()
	manager := NewJobManager(repo, repo)

	jobs := []job.BuildJob{
		{
			ID:     "build-1",
			Status: runner.BuildStatus("success"),
			Result: &runner.BuildResult{
				Duration:     10 * time.Second,
				ArtifactSize: 1000,
			},
		},
		{
			ID:     "build-2",
			Status: runner.BuildStatus("success"),
			Result: &runner.BuildResult{
				Duration:     20 * time.Second,
				ArtifactSize: 2000,
			},
		},
		{
			ID:     "build-3",
			Status: runner.BuildStatus("failed"),
			Result: &runner.BuildResult{
				Duration:     30 * time.Second,
				ArtifactSize: 0,
			},
		},
		{
			ID:     "build-4",
			Status: runner.BuildStatus("running"),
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

	if summary.Total != 4 {
		t.Errorf("expected total 4, got %d", summary.Total)
	}

	if summary.Success != 2 || summary.Failed != 1 {
		t.Errorf("unexpected success/failed counts: %d/%d",
			summary.Success, summary.Failed)
	}

	if math.Abs(summary.SuccessRate-66.6666666667) > 0.0001 {
		t.Errorf("unexpected success rate: %f", summary.SuccessRate)
	}

	if math.Abs(summary.FailureRate-33.3333333333) > 0.0001 {
		t.Errorf("unexpected failure rate: %f", summary.FailureRate)
	}

	if summary.AverageDuration != 20 {
		t.Errorf("expected average duration 20, got %f",
			summary.AverageDuration)
	}

	if summary.TotalArtifactSize != 3000 {
		t.Errorf("expected artifact size 3000, got %d",
			summary.TotalArtifactSize)
	}
}
