package job

import (
	"time"

	"github.com/kings2000/gameforge/internal/runner"
)

type BuildJob struct {
	ID        string              `json:"id"`
	Engine    string              `json:"engine"`
	Platform  string              `json:"platform"`
	Status    runner.BuildStatus  `json:"status"`
	Result    *runner.BuildResult `json:"result,omitempty"`
	Error     string              `json:"error,omitempty"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
}
