package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/kings2000/gameforge/internal/api"
	"github.com/kings2000/gameforge/internal/storage"
)

func main() {

	workingDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	dataDir := filepath.Join(workingDir, "Data")

	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatal(err)
	}

	dbPath := filepath.Join(dataDir, "gameforge.db")

	repo, err := storage.NewSQLiteRepository(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()

	server := api.NewServerWithRepository(repo, repo)

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	log.Println("GameForge API starting on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
