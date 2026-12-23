package workers

import (
	"context"
	"log"
	"time"
)

// Run serially so slow deliveries cannot create overlapping batches.
func Run(ctx context.Context, period time.Duration, task func(context.Context) error, failed func(context.Context)) {
	for ctx.Err() == nil {
		if task(ctx) != nil && ctx.Err() == nil {
			log.Print("background check failed")
			if failed != nil {
				failed(ctx)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(period):
		}
	}
}
