package runner

type RetentionPolicy struct {
	MaxAgeDays       int      `json:"max_age_days"`
	KeepLatest       int      `json:"keep_latest"`
	PreserveBuildIDs []string `json:"preserve_build_ids"`
	DryRun           bool     `json:"dry_run"`
}
