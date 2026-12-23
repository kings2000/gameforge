package job

type BuildSummary struct {
	Total             int     `json:"total"`
	Success           int     `json:"success"`
	Failed            int     `json:"failed"`
	Running           int     `json:"running"`
	Queued            int     `json:"queued"`
	SuccessRate       float64 `json:"success_rate"`
	FailureRate       float64 `json:"failure_rate"`
	AverageDuration   float64 `json:"average_duration_seconds"`
	TotalArtifactSize int64   `json:"total_artifact_size_bytes"`
}
