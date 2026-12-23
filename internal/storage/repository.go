package storage

import (
	"github.com/kings2000/gameforge/internal/job"
)

type JobRepository interface {
	Create(job job.BuildJob) error
	Get(id string) (job.BuildJob, error)
	List(sortBy string, order string) ([]job.BuildJob, error)
	Update(job job.BuildJob) error

	AppendLog(id string, output string) error
	GetLogs(is string) (string, error)
}
