package job

import (
	"time"

	"github.com/kings2000/gameforge/internal/runner"
)

type BuildJob struct {
	ID        string
	Status    runner.BuildStatus
	Result    *runner.BuildResult
	Error     string
	CreatedAt time.Time
	UpdatedAt time.Time
}
