package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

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
	buildJobs, err := s.jobs.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(buildJobs)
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
