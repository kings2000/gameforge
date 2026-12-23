package api

import (
	"log"
	"sync"
	"time"

	"github.com/kings2000/gameforge/internal/runner"
)

type RetentionScheduler struct {
	jobs     *JobManager
	policy   runner.RetentionPolicy
	interval time.Duration
	stop     chan struct{}
	stopOnce sync.Once
}

func NewRetentionScheduler(
	jobs *JobManager,
	policy runner.RetentionPolicy,
	interval time.Duration,
) *RetentionScheduler {
	return &RetentionScheduler{
		jobs:     jobs,
		policy:   policy,
		interval: interval,
		stop:     make(chan struct{}),
	}
}

func (s *RetentionScheduler) Start() {
	ticker := time.NewTicker(s.interval)

	go func() {
		defer ticker.Stop()
		s.runCleanup()

		for {
			select {
			case <-ticker.C:
				s.runCleanup()

			case <-s.stop:
				return
			}
		}
	}()
}

func (s *RetentionScheduler) Stop() {
	s.stopOnce.Do(func() {
		close(s.stop)
	})
}

func (s *RetentionScheduler) runCleanup() {
	count, freedSpace, err := s.jobs.ApplyRetentionPolicy(s.policy)
	if err != nil {
		log.Printf("Retention cleanup failed: %v", err)
		return
	}

	log.Printf(
		"Retention cleanup completed. DryRun: %t, Artifacts: %d, Space: %d bytes",
		s.policy.DryRun,
		count,
		freedSpace,
	)
}
