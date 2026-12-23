CREATE TABLE IF NOT EXISTS build_jobs (
    id TEXT PRIMARY KEY,
    status TEXT NOT NULL,
    result_json TEXT,
    error TEXT NOT NULL DEFAULT '',
    engine TEXT NOT NULL DEFAULT '',
    platform TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS build_logs (
    job_id TEXT PRIMARY KEY,
    output TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (job_id) REFERENCES build_jobs(id)
);

CREATE TABLE IF NOT EXISTS artifacts (
    id TEXT PRIMARY KEY,
    build_id TEXT NOT NULL,
    project_path TEXT NOT NULL,
    name TEXT NOT NULL,
    path TEXT NOT NULL,
    engine TEXT NOT NULL,
    platform TEXT NOT NULL,
    size INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    FOREIGN KEY (build_id) REFERENCES build_jobs(id)
);