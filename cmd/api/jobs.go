package main

import (
	"context"
	"time"
)

func (app *application) startBackgroundJobs(ctx context.Context) {
	jobs := []struct {
		name     string
		interval time.Duration
		fn       func(context.Context)
	}{
		{"expire_holds", time.Minute, app.runExpireHoldsJob},
		{"expire_briefs", time.Hour, app.runExpireBriefsJob},
		{"reconcile_payments", 5 * time.Minute, app.runReconcilePaymentsJob},
		{"billing_run", 24 * time.Hour, app.runDailyBillingJob},
	}

	for _, j := range jobs {
		j := j
		app.wg.Add(1)
		go func() {
			defer app.wg.Done()
			ticker := time.NewTicker(j.interval)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					j.fn(ctx)
				}
			}
		}()
	}
}

func (app *application) runExpireHoldsJob(ctx context.Context)       { _ = ctx }
func (app *application) runExpireBriefsJob(ctx context.Context)      { _ = ctx }
func (app *application) runReconcilePaymentsJob(ctx context.Context) { _ = ctx }
func (app *application) runDailyBillingJob(ctx context.Context)      { _ = ctx }
