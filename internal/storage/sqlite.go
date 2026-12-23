package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "embed"

	"github.com/kings2000/gameforge/internal/job"
	"github.com/kings2000/gameforge/internal/runner"
	_ "modernc.org/sqlite"
)

var ErrArtifactNotFound = errors.New("artifact not found")

//go:embed migrations/001_initial_schema.sql
var schema string

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize database schema: %w", err)
	}

	if err := ensureBuildJobColumns(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate build job columns: %w", err)
	}

	var checksumExists bool
	rows, err := db.Query(`PRAGMA table_info(artifacts)`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("inspect artifacts table: %w", err)
	}

	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, primaryKey int
		var defaultValue sql.NullString

		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			db.Close()
			return nil, err
		}

		if name == "checksum" {
			checksumExists = true
		}
	}

	if err := rows.Close(); err != nil {
		db.Close()
		return nil, err
	}

	if !checksumExists {
		_, err := db.Exec(`
		ALTER TABLE artifacts
		ADD COLUMN checksum TEXT NOT NULL DEFAULT '';
	`)
		if err != nil {
			db.Close()
			return nil, fmt.Errorf("add artifact checksum column: %w", err)
		}
	}

	return &SQLiteRepository{db: db}, nil
}

func (s *SQLiteRepository) Create(buildJob job.BuildJob) error {
	resultJSON, err := encodeResult(buildJob.Result)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`
		INSERT INTO build_jobs
		(id, status, result_json, error, engine, platform, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`,
		buildJob.ID,
		string(buildJob.Status),
		resultJSON,
		buildJob.Error,
		buildJob.Engine,
		buildJob.Platform,
		buildJob.CreatedAt.Format(time.RFC3339Nano),
		buildJob.UpdatedAt.Format(time.RFC3339Nano),
	)

	if err != nil {
		return fmt.Errorf("create build job: %w", err)
	}

	return nil
}

func (s *SQLiteRepository) Get(id string) (job.BuildJob, error) {
	var buildJob job.BuildJob
	var status string
	var resultJSON sql.NullString
	var createdAt, updatedAt string

	err := s.db.QueryRow(`
		SELECT id, status, result_json, error,
       		engine, platform, created_at, updated_at
		FROM build_jobs
		WHERE id = ?
		`, id,
	).Scan(
		&buildJob.ID,
		&status,
		&resultJSON,
		&buildJob.Error,
		&buildJob.Engine,
		&buildJob.Platform,
		&createdAt,
		&updatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return job.BuildJob{}, ErrJobNotFound
	}

	if err != nil {
		return job.BuildJob{}, fmt.Errorf("get build job: %w", err)
	}

	buildJob.Status = runner.BuildStatus(status)

	buildJob.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return job.BuildJob{}, fmt.Errorf("parse created_at: %w", err)
	}

	buildJob.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		return job.BuildJob{}, fmt.Errorf("parse updated_at: %w", err)
	}

	if resultJSON.Valid {
		var result runner.BuildResult

		if err := json.Unmarshal([]byte(resultJSON.String), &result); err != nil {
			return job.BuildJob{}, fmt.Errorf("decode build result: %w", err)
		}

		buildJob.Result = &result
	}

	return buildJob, nil
}

func (s *SQLiteRepository) Update(buildJob job.BuildJob) error {
	resultJSON, err := encodeResult(buildJob.Result)
	if err != nil {
		return err
	}

	result, err := s.db.Exec(`
		UPDATE build_jobs
		SET status = ?, result_json = ?, error = ?,
			engine = ?, platform = ?,
			created_at = ?, updated_at = ?
		WHERE id = ?`,
		string(buildJob.Status),
		resultJSON,
		buildJob.Error,
		buildJob.Engine,
		buildJob.Platform,
		buildJob.CreatedAt.Format(time.RFC3339Nano),
		buildJob.UpdatedAt.Format(time.RFC3339Nano),
		buildJob.ID,
	)

	if err != nil {
		return fmt.Errorf("update build job: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated rows: %w", err)
	}

	if rowsAffected == 0 {
		return ErrJobNotFound
	}

	return nil
}

func (s *SQLiteRepository) Close() error {
	return s.db.Close()
}

func encodeResult(result *runner.BuildResult) (any, error) {
	if result == nil {
		return nil, nil
	}

	data, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("encode build result: %w", err)
	}

	return string(data), nil
}

func (s *SQLiteRepository) List(sortBy string, order string) ([]job.BuildJob, error) {

	if sortBy == "" {
		sortBy = "created_at"
	}

	if order == "" {
		order = "desc"
	}

	allowedSortFields := map[string]string{
		"created_at": "created_at",
		"updated_at": "updated_at",
		"engine":     "engine",
		"platform":   "platform",
	}

	column, exists := allowedSortFields[sortBy]
	if !exists {
		return nil, fmt.Errorf("unsupported sort field: %s", sortBy)
	}

	order = strings.ToUpper(order)

	if order != "ASC" && order != "DESC" {
		return nil, fmt.Errorf("unsupported sort order: %s", order)
	}

	query := fmt.Sprintf(`
    	SELECT id, status, result_json, error, engine, platform, created_at, updated_at
		FROM build_jobs
		ORDER BY %s %s
	`, column, order)

	rows, err := s.db.Query(query)

	if err != nil {
		return nil, fmt.Errorf("list build jobs: %w", err)
	}
	defer rows.Close()

	var jobs []job.BuildJob

	for rows.Next() {
		var buildJob job.BuildJob
		var status string
		var resultJSON sql.NullString
		var createdAt, updatedAt string

		err := rows.Scan(
			&buildJob.ID,
			&status,
			&resultJSON,
			&buildJob.Error,
			&buildJob.Engine,
			&buildJob.Platform,
			&createdAt,
			&updatedAt,
		)
		if err != nil {

			return nil, err
		}

		buildJob.Status = runner.BuildStatus(status)
		buildJob.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, err
		}

		buildJob.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt)
		if err != nil {
			return nil, err
		}

		if resultJSON.Valid {
			var result runner.BuildResult

			if err := json.Unmarshal([]byte(resultJSON.String), &result); err != nil {
				return nil, err
			}

			buildJob.Result = &result
		}

		jobs = append(jobs, buildJob)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return jobs, nil
}

func (s *SQLiteRepository) AppendLog(id string, output string) error {
	result, err := s.db.Exec(`
		INSERT INTO build_logs (job_id, output)
		VALUES (?, ?)
		ON CONFLICT(job_id)
		DO UPDATE SET output = output || excluded.output
	`, id, output)

	if err != nil {
		return fmt.Errorf("append build log: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrJobNotFound
	}

	return nil
}

func (s *SQLiteRepository) GetLogs(id string) (string, error) {
	var output string

	err := s.db.QueryRow(`
		SELECT COALESCE(
			(SELECT output FROM build_logs WHERE job_id = ?),
			''
		)
		FROM build_jobs
		WHERE id = ?
	`, id, id).Scan(&output)

	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrJobNotFound
	}

	if err != nil {
		return "", fmt.Errorf("get build logs: %w", err)
	}

	return output, nil
}

func (s *SQLiteRepository) GetArtifact(id string) (runner.Artifact, error) {
	var artifact runner.Artifact
	var createdAt string

	err := s.db.QueryRow(`
		SELECT id, build_id, project_path, name, path,
		       engine, platform, size, checksum, created_at
		FROM artifacts
		WHERE id = ?`, id,
	).Scan(
		&artifact.ID,
		&artifact.BuildID,
		&artifact.ProjectPath,
		&artifact.Name,
		&artifact.Path,
		&artifact.Engine,
		&artifact.Platform,
		&artifact.Size,
		&artifact.Checksum,
		&createdAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return runner.Artifact{}, ErrArtifactNotFound
	}

	if err != nil {
		return runner.Artifact{}, fmt.Errorf("get artifact: %w", err)
	}

	artifact.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return runner.Artifact{}, fmt.Errorf("parse artifact created_at: %w", err)
	}

	return artifact, nil
}

func (s *SQLiteRepository) ListArtifactByBuild(buildID string) ([]runner.Artifact, error) {
	rows, err := s.db.Query(`
		SELECT id, build_id, project_path, name, path,
		       engine, platform, size, checksum, created_at
		FROM artifacts
		WHERE build_id = ?
		ORDER BY created_at DESC`,
		buildID,
	)
	if err != nil {
		return nil, fmt.Errorf("list build artifacts: %w", err)
	}
	defer rows.Close()

	var artifacts []runner.Artifact

	for rows.Next() {
		var artifact runner.Artifact
		var createdAt string

		err := rows.Scan(
			&artifact.ID,
			&artifact.BuildID,
			&artifact.ProjectPath,
			&artifact.Name,
			&artifact.Path,
			&artifact.Engine,
			&artifact.Platform,
			&artifact.Size,
			&artifact.Checksum,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan artifact: %w", err)
		}

		artifact.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse artifact created_at: %w", err)
		}

		artifacts = append(artifacts, artifact)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate artifacts: %w", err)
	}

	return artifacts, nil
}

func (r *SQLiteRepository) DeleteArtifact(id string) error {
	result, err := r.db.Exec(
		`DELETE FROM artifacts WHERE id = ?`,
		id,
	)
	if err != nil {
		return fmt.Errorf("delete artifact: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted artifact: %w", err)
	}

	if rowsAffected == 0 {
		return ErrArtifactNotFound
	}

	return nil
}

func (r *SQLiteRepository) ListAllArtifact() ([]runner.Artifact, error) {
	rows, err := r.db.Query(`
		SELECT id, build_id, project_path, name, path,
		       engine, platform, size, checksum, created_at
		FROM artifacts
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list artifacts: %w", err)
	}
	defer rows.Close()

	artifacts := make([]runner.Artifact, 0)

	for rows.Next() {
		var artifact runner.Artifact
		var createdAt string

		err := rows.Scan(
			&artifact.ID,
			&artifact.BuildID,
			&artifact.ProjectPath,
			&artifact.Name,
			&artifact.Path,
			&artifact.Engine,
			&artifact.Platform,
			&artifact.Size,
			&artifact.Checksum,
			&createdAt,
		)
		if err != nil {
			return nil, err
		}

		artifact.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse artifact creation time: %w", err)
		}

		artifacts = append(artifacts, artifact)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return artifacts, nil
}

func ensureBuildJobColumns(db *sql.DB) error {
	columns := []string{"engine", "platform"}

	for _, column := range columns {
		rows, err := db.Query("PRAGMA table_info(build_jobs)")
		if err != nil {
			return err
		}

		exists := false

		for rows.Next() {
			var cid int
			var name, dataType string
			var notNull, primaryKey int
			var defaultValue sql.NullString

			if err := rows.Scan(
				&cid,
				&name,
				&dataType,
				&notNull,
				&defaultValue,
				&primaryKey,
			); err != nil {
				rows.Close()
				return err
			}

			if name == column {
				exists = true
			}
		}

		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}

		rows.Close()

		if !exists {
			query := fmt.Sprintf(
				"ALTER TABLE build_jobs ADD COLUMN %s TEXT NOT NULL DEFAULT ''",
				column,
			)

			if _, err := db.Exec(query); err != nil {
				return err
			}
		}
	}

	return nil
}

func (r *SQLiteRepository) SaveArtifact(artifact runner.Artifact) error {
	_, err := r.db.Exec(`
        INSERT INTO artifacts (
            id, build_id, project_path, name, path,
            engine, platform, size, checksum, created_at
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `,
		artifact.ID,
		artifact.BuildID,
		artifact.ProjectPath,
		artifact.Name,
		artifact.Path,
		artifact.Engine,
		artifact.Platform,
		artifact.Size,
		artifact.Checksum,
		artifact.CreatedAt.Format(time.RFC3339Nano),
	)

	if err != nil {
		return fmt.Errorf("save artifact: %w", err)
	}

	return nil
}
