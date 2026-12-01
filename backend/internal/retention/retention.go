package retention

import (
	"context"
	"log/slog"
	"time"
)

type Purger interface {
	PurgeBefore(ctx context.Context, cutoff time.Time) (opens, emails int64, err error)
}

type Job struct {
	purger   Purger
	keep     time.Duration
	interval time.Duration
	now      func() time.Time
}

func New(p Purger, keepDays int, interval time.Duration) *Job {
	return &Job{
		purger:   p,
		keep:     time.Duration(keepDays) * 24 * time.Hour,
		interval: interval,
		now:      time.Now,
	}
}

func (j *Job) Run(ctx context.Context) {
	j.purge(ctx)
	ticker := time.NewTicker(j.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			j.purge(ctx)
		}
	}
}

func (j *Job) purge(ctx context.Context) {
	opCtx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	opens, emails, err := j.purger.PurgeBefore(opCtx, j.now().Add(-j.keep))
	if err != nil {
		slog.Error("retention purge", "err", err)
		return
	}
	if opens > 0 || emails > 0 {
		slog.Info("retention purge", "opens", opens, "emails", emails)
	}
}
