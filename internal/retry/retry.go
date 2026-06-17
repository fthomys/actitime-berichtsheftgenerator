package retry

import (
	"context"
	"log/slog"
	"time"
)

func Do(ctx context.Context, attempts int, base time.Duration, isRetryable func(error) bool, fn func() error) error {
	if attempts < 1 {
		attempts = 1
	}

	log := slog.With("component", "retry")

	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		if attempt > 1 {
			backoff := base << (attempt - 2)
			log.Debug("retrying after backoff", "attempt", attempt, "of", attempts, "backoff", backoff, "err", err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		err = fn()
		if err == nil {
			return nil
		}
		if !isRetryable(err) {
			return err
		}
		if attempt == attempts {
			log.Warn("giving up after retries", "attempts", attempts, "err", err)
		}
	}
	return err
}
