package relay

import (
	"context"
	"sync/atomic"
	"time"

	"example.com/gridpulse/internal/util/ctxwait"
)

func WatchHold(ctx context.Context, d time.Duration, fired *atomic.Bool) error {
	if d <= 0 {
		return ctx.Err()
	}
	if err := ctxwait.Until(ctx, d); err != nil {
		return err
	}
	fired.Store(true)
	return nil
}
