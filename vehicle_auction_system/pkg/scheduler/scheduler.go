package scheduler

import (
	"context"
	"sync"
	"time"

	"vehicle_auction_system/pkg/logger"
)

// Job represents a background task that runs at a fixed interval.
type Job struct {
	Name     string
	Interval time.Duration
	Fn       func(ctx context.Context) error
}

// Scheduler manages and runs background jobs.
type Scheduler struct {
	jobs   []Job
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// New creates a new Scheduler.
func New() *Scheduler {
	return &Scheduler{}
}

// AddJob registers a job to be run.
func (s *Scheduler) AddJob(job Job) {
	s.jobs = append(s.jobs, job)
}

// Start launches all registered jobs in separate goroutines.
func (s *Scheduler) Start(ctx context.Context) {
	ctx, s.cancel = context.WithCancel(ctx)

	for _, job := range s.jobs {
		s.wg.Add(1)
		go s.runJob(ctx, job)
	}

	logger.Log.Infof("Scheduler started with %d jobs", len(s.jobs))
}

// Stop gracefully stops all jobs.
func (s *Scheduler) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.wg.Wait()
	logger.Log.Info("Scheduler stopped")
}

func (s *Scheduler) runJob(ctx context.Context, job Job) {
	defer s.wg.Done()

	ticker := time.NewTicker(job.Interval)
	defer ticker.Stop()

	logger.Log.Infof("Job [%s] started (interval: %s)", job.Name, job.Interval)

	for {
		select {
		case <-ctx.Done():
			logger.Log.Infof("Job [%s] stopped", job.Name)
			return
		case <-ticker.C:
			if err := job.Fn(ctx); err != nil {
				logger.Log.Errorf("Job [%s] error: %v", job.Name, err)
			}
		}
	}
}
