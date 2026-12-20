package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
