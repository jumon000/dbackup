package scheduler

import (
	"context"
	"fmt"

	"github.com/robfig/cron/v3"

	"github.com/jumon000/dbackup/dbackup/internal/backup"
	"github.com/jumon000/dbackup/dbackup/internal/config"
	"github.com/jumon000/dbackup/dbackup/internal/logger"
)

// Run starts a cron loop that fires backup.Run on the schedule configured
// in cfg.Schedule.Cron. It blocks until ctx is cancelled (e.g. Ctrl+C),
// then waits for any in-flight backup to finish before returning.
func Run(ctx context.Context, cfg *config.Config, log *logger.Logger) error {
	if !cfg.Schedule.Enabled {
		return fmt.Errorf("scheduling is not enabled: set schedule.enabled: true in the config")
	}
	if cfg.Schedule.Cron == "" {
		return fmt.Errorf("schedule.cron is required, e.g. \"0 2 * * *\" for daily at 2 AM")
	}

	c := cron.New()
	_, err := c.AddFunc(cfg.Schedule.Cron, func() {
		if err := backup.Run(ctx, cfg, log); err != nil {
			log.Error("scheduled backup failed: %v", err)
		}
	})
	if err != nil {
		return fmt.Errorf("scheduler: invalid cron expression %q: %w", cfg.Schedule.Cron, err)
	}

	log.Info("scheduler started: cron=%q db=%s", cfg.Schedule.Cron, cfg.Database.Type)
	c.Start()

	<-ctx.Done()
	log.Info("scheduler stopping, waiting for in-flight backup to finish...")
	stopCtx := c.Stop()
	<-stopCtx.Done()
	log.Info("scheduler stopped")

	return nil
}
