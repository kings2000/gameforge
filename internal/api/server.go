package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/kings2000/gameforge/internal/job"
	"github.com/kings2000/gameforge/internal/runner"
	"github.com/kings2000/gameforge/internal/storage"
)

type Server struct {
	jobs *JobManager
}

func NewServer() *Server {
	repo := storage.NewMemoryRepository()
	return NewServerWithRepository(repo, repo)
}

func NewServerWithRepository(
	repo storage.JobRepository,
	artifacts storage.ArtifactRepository,
) *Server {
	return &Server{
		jobs: NewJobManager(repo, artifacts),
	}
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/builds", s.handleBuild)
	mux.HandleFunc("GET /api/builds/{id}", s.handleGetBuild)
	mux.HandleFunc("GET /api/builds", s.handleListBuilds)
	mux.HandleFunc("GET /api/builds/{id}/logs", s.handleGetBuildLogs)
	mux.HandleFunc("GET /api/builds/{id}/logs/stream", s.handleStreamBuildLogs)

	mux.HandleFunc("GET /api/artifacts/{id}", s.handleGetArtifact)
	mux.HandleFunc("GET /api/builds/{id}/artifacts", s.handleListBuildArtifacts)
	mux.HandleFunc("GET /api/artifacts/{id}/download", s.handleDownloadArtifact)
	mux.HandleFunc("GET /api/artifacts/{id}/verify", s.handleVerifyArtifact)
	mux.HandleFunc("DELETE /api/artifacts/{id}", s.handleDeleteArtifact)
	mux.HandleFunc("POST /api/artifacts/cleanup", s.handleCleanupArtifacts)
	mux.HandleFunc("POST /api/artifacts/retention", s.handleApplyRetentionPolicy)
	mux.HandleFunc("GET /api/builds/summary", s.handleBuildSummary)
}

func (s *Server) handleBuild(w http.ResponseWriter, r *http.Request) {
	var request runner.BuildRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid build request", http.StatusBadRequest)
		return
	}

	if err := runner.ValidateBuildRequest(request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	buildJob, err := s.jobs.Create(request)
	if err != nil {
		http.Error(w, "Failed to create build job", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)

	json.NewEncoder(w).Encode(buildJob)
}

func (s *Server) handleGetBuild(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	buildJob, err := s.jobs.Get(id)
	if err != nil {
		http.Error(w, "Build job not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(buildJob); err != nil {
		http.Error(w, "Failed to encode build job", http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleListBuilds(w http.ResponseWriter, r *http.Request) {
	engine := r.URL.Query().Get("engine")
	platform := r.URL.Query().Get("platform")
	status := r.URL.Query().Get("status")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	search := r.URL.Query().Get("search")

	var fromDate, toDate time.Time

	if from != "" {
		parsed, err := time.Parse("2006-01-02", from)
		if err != nil {
			http.Error(w, "Invalid from date. Use YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		fromDate = parsed
	}

	if to != "" {
		parsed, err := time.Parse("2006-01-02", to)
		if err != nil {
			http.Error(w, "Invalid to date. Use YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		toDate = parsed
	}

	if !fromDate.IsZero() && !toDate.IsZero() && fromDate.After(toDate) {
		http.Error(w, "From date cannot be after to date", http.StatusBadRequest)
		return
	}

	if !toDate.IsZero() {
		toDate = toDate.AddDate(0, 0, 1)
	}

	limit := 20
	offset := 0

	if limitStr != "" {
		parsed, err := strconv.Atoi(limitStr)
		if err != nil || parsed <= 0 {
			http.Error(w, "Limit must be a positive integer", http.StatusBadRequest)
			return
		}
		limit = parsed

		if limit > 100 {
			limit = 100
		}
	}

	if offsetStr != "" {
		parsed, err := strconv.Atoi(offsetStr)
		if err != nil || parsed < 0 {
			http.Error(w, "Offset must be a non-negative integer", http.StatusBadRequest)
			return
		}
		offset = parsed
	}

	sortBy := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")

	buildJobs, err := s.jobs.List(sortBy, order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if buildJobs == nil {
		buildJobs = make([]job.BuildJob, 0)
	}

	if engine != "" || platform != "" || status != "" ||
		search != "" || !fromDate.IsZero() || !toDate.IsZero() {

		filteredJobs := make([]job.BuildJob, 0)

		for _, buildJob := range buildJobs {

			matchesSearch := search == "" ||
				strings.Contains(strings.ToLower(buildJob.ID), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(buildJob.Engine), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(buildJob.Platform), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(string(buildJob.Status)), strings.ToLower(search))

			if matchesSearch && (engine == "" || strings.EqualFold(buildJob.Engine, engine)) &&
				(platform == "" || strings.EqualFold(buildJob.Platform, platform)) &&
				(status == "" || strings.EqualFold(string(buildJob.Status), status)) &&
				(fromDate.IsZero() || !buildJob.CreatedAt.Before(fromDate)) &&
				(toDate.IsZero() || buildJob.CreatedAt.Before(toDate)) {

				filteredJobs = append(filteredJobs, buildJob)
			}
		}

		buildJobs = filteredJobs
	}

	total := len(buildJobs)

	if offset > len(buildJobs) {
		offset = len(buildJobs)
	}

	buildJobs = buildJobs[offset:]

	if limit > 0 && limit < len(buildJobs) {
		buildJobs = buildJobs[:limit]
	}

	hasMore := offset+len(buildJobs) < total

	w.Header().Set("Content-Type", "application/json")

	response := BuildListResponse{
		Total:   total,
		Limit:   limit,
		Offset:  offset,
		HasMore: hasMore,
		Builds:  buildJobs,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode build list", http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleGetBuildLogs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	logs, err := s.jobs.GetLogs(id)
	if err != nil {
		if errors.Is(err, storage.ErrJobNotFound) {
			http.Error(w, "Build job not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Failed to retrieve build logs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(logs))
}

func (s *Server) handleStreamBuildLogs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	buildJob, err := s.jobs.Get(id)
	if err != nil {
		if errors.Is(err, storage.ErrJobNotFound) {
			http.Error(w, "Build job not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Failed to retrieve build job", http.StatusInternalServerError)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	logs, ch, err := s.jobs.SubscribeLogsWithSnapshot(id)
	if err != nil {
		http.Error(w, "Failed to retrieve build logs", http.StatusInternalServerError)
		return
	}

	defer s.jobs.UnsubscribeLogs(id, ch)

	// Send previously saved logs.
	if logs != "" {
		for _, line := range strings.Split(strings.TrimRight(logs, "\r\n"), "\n") {
			fmt.Fprintf(w, "data: %s\n", line)
		}
		fmt.Fprint(w, "\n")
		flusher.Flush()
	}

	// If the build has already finished, return after sending its logs.
	if buildJob.Status != runner.BuildQueued &&
		buildJob.Status != runner.BuildStatus("running") {
		return
	}

	for {
		select {
		case <-r.Context().Done():
			return

		case output, ok := <-ch:
			if !ok {
				return
			}

			for _, line := range strings.Split(strings.TrimRight(output, "\r\n"), "\n") {
				fmt.Fprintf(w, "data: %s\n", line)
			}

			fmt.Fprint(w, "\n")
			flusher.Flush()
		}
	}
}

func (s *Server) handleGetArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	artifact, err := s.jobs.GetArtifact(id)
	if err != nil {
		http.Error(w, "Artifact not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(artifact); err != nil {
		http.Error(w, "Failed to encode artifact", http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleListBuildArtifacts(w http.ResponseWriter, r *http.Request) {
	buildID := r.PathValue("id")

	artifacts, err := s.jobs.ListBuildArtifacts(buildID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(artifacts); err != nil {
		http.Error(w, "Failed to encode artifacts", http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleDownloadArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	artifact, err := s.jobs.GetArtifact(id)
	if err != nil {
		http.Error(w, "Artifact not found", http.StatusNotFound)
		return
	}

	info, err := os.Stat(artifact.Path)
	if err != nil {
		http.Error(w, "Artifact file not found", http.StatusNotFound)
		return
	}

	if !info.Mode().IsRegular() {
		http.Error(w, "Artifact is not a regular file", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", artifact.Name))
	w.Header().Set("Content-Type", "application/octet-stream")

	http.ServeFile(w, r, artifact.Path)
}

func (s *Server) handleVerifyArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	valid, err := s.jobs.VerifyArtifact(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]any{
		"artifact_id": id,
		"valid":       valid,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode verification result", http.StatusInternalServerError)
		return
	}
}

func isArtifactPathSafe(artifact runner.Artifact) (bool, error) {
	projectPath, err := filepath.Abs(artifact.ProjectPath)
	if err != nil {
		return false, err
	}

	artifactPath, err := filepath.Abs(artifact.Path)
	if err != nil {
		return false, err
	}

	relativePath, err := filepath.Rel(projectPath, artifactPath)
	if err != nil {
		return false, err
	}

	if relativePath == "." || relativePath == ".." ||
		strings.HasPrefix(relativePath, ".."+string(os.PathSeparator)) {
		return false, nil
	}

	return true, nil
}

func (s *Server) handleDeleteArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	artifact, err := s.jobs.GetArtifact(id)
	if err != nil {
		http.Error(w, "Artifact not found", http.StatusNotFound)
		return
	}

	safe, err := isArtifactPathSafe(artifact)
	if err != nil {
		http.Error(w, "Failed to validate artifact path", http.StatusInternalServerError)
		return
	}

	if !safe {
		http.Error(w, "Artifact path is outside the project directory", http.StatusForbidden)
		return
	}

	if err := s.jobs.DeleteArtifact(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCleanupArtifacts(w http.ResponseWriter, r *http.Request) {
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil || days <= 0 {
		http.Error(w, "Invalid retention period. Provide days greater than zero.", http.StatusBadRequest)
		return
	}

	count, freedSpace, err := s.jobs.CleanupArtifacts(time.Duration(days) * 24 * time.Hour)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]any{
		"deleted_count": count,
		"freed_bytes":   freedSpace,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode cleanup result", http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleApplyRetentionPolicy(w http.ResponseWriter, r *http.Request) {
	var policy runner.RetentionPolicy

	if err := json.NewDecoder(r.Body).Decode(&policy); err != nil {
		http.Error(w, "Invalid retention policy", http.StatusBadRequest)
		return
	}

	if policy.MaxAgeDays <= 0 || policy.KeepLatest < 0 {
		http.Error(
			w,
			"MaxAgeDays must be greater than zero and KeepLatest cannot be negative",
			http.StatusBadRequest,
		)
		return
	}

	count, freedSpace, err := s.jobs.ApplyRetentionPolicy(policy)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]any{
		"dry_run": policy.DryRun,
	}

	if policy.DryRun {
		response["would_delete_count"] = count
		response["would_free_bytes"] = freedSpace
	} else {
		response["deleted_count"] = count
		response["freed_bytes"] = freedSpace
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode retention result", http.StatusInternalServerError)
		return
	}
}

func (s *Server) StartRetentionScheduler(
	policy runner.RetentionPolicy,
	interval time.Duration,
) *RetentionScheduler {
	scheduler := NewRetentionScheduler(s.jobs, policy, interval)
	scheduler.Start()

	return scheduler
}

func (s *Server) handleBuildSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := s.jobs.GetSummary()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(summary); err != nil {
		http.Error(w, "Failed to encode build summary", http.StatusInternalServerError)
		return
	}
}
