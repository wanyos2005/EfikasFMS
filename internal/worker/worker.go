// Package worker runs background jobs on a 1-minute ticker.
// Jobs: retry failed SMS/email deliveries, escalate unread critical alerts,
// send daily digests at 07:00 UTC, and check overdue supplier invoices hourly.
package worker

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"fuel-erp/internal/config"
	"fuel-erp/internal/modules/notify"
)

// Worker holds the DB pool and notify repository used for background jobs.
type Worker struct {
	pool *pgxpool.Pool
	repo *notify.Repository
	cfg  *config.Config
}

// New creates a new Worker. Call Start to begin the ticker loop.
func New(pool *pgxpool.Pool, cfg *config.Config) *Worker {
	return &Worker{
		pool: pool,
		repo: notify.NewRepository(pool),
		cfg:  cfg,
	}
}

// Start begins the 1-minute ticker loop. Blocks until ctx is cancelled.
// Run in a goroutine: go w.Start(ctx)
func (w *Worker) Start(ctx context.Context) {
	log.Info().Msg("background worker started")
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	// Run immediately on start so we don't wait 1 minute for first execution
	w.runTick(ctx, time.Now().UTC())

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("background worker stopped")
			return
		case t := <-ticker.C:
			w.runTick(ctx, t.UTC())
		}
	}
}

// runTick executes all background jobs for every active tenant.
func (w *Worker) runTick(ctx context.Context, t time.Time) {
	tenants := w.repo.GetActiveTenants(ctx)
	if len(tenants) == 0 {
		return
	}

	for _, tenant := range tenants {
		// 1. Retry pending SMS/email deliveries (every tick)
		notify.RetryDeliveries(ctx, w.repo, tenant)

		// 2. Escalate unread critical alerts older than 4 hours (every tick, idempotent)
		notify.EscalateCritical(ctx, w.repo, tenant)

		// 3. Daily digest at 07:00 UTC (once per day, within the first minute of the hour)
		if t.Hour() == 7 && t.Minute() == 0 {
			log.Info().Str("tenant", tenant).Msg("worker: sending daily digests")
			notify.SendDigests(ctx, w.repo, tenant)
		}

		// 4. Overdue invoice check (once per hour, at :00)
		if t.Minute() == 0 {
			log.Info().Str("tenant", tenant).Msg("worker: checking overdue invoices")
			sent := notify.CheckOverdueInvoices(ctx, w.repo, tenant)
			if sent > 0 {
				log.Info().Str("tenant", tenant).Int("alerts_sent", sent).Msg("worker: overdue invoice alerts sent")
			}
		}
	}
}
