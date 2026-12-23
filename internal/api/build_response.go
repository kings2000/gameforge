package api

import "github.com/kings2000/gameforge/internal/job"

type BuildListResponse struct {
	Total   int            `json:"total"`
	Limit   int            `json:"limit"`
	Offset  int            `json:"offset"`
	HasMore bool           `json:"has_more"`
	Builds  []job.BuildJob `json:"builds"`
}
