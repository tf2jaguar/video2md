package retry

import (
	"context"
	"time"
)

func Do(ctx context.Context, attempts int, delay time.Duration, fn func() error) error {
	if attempts < 1 {
		attempts = 1
	}
	var last error
	for i := 0; i < attempts; i++ {
		if err := fn(); err != nil {
			last = err
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
			continue
		}
		return nil
	}
	return last
}

type Attempt struct {
	Index int
	Error error
}

func DoIf(ctx context.Context, attempts int, backoff func(attempt int) time.Duration, shouldRetry func(error) bool, onRetry func(Attempt), fn func() error) error {
	if attempts < 1 {
		attempts = 1
	}
	if backoff == nil {
		backoff = func(int) time.Duration { return 0 }
	}
	if shouldRetry == nil {
		shouldRetry = func(error) bool { return false }
	}

	var last error
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := fn(); err != nil {
			last = err
			if !shouldRetry(err) || attempt == attempts {
				return err
			}
			if onRetry != nil {
				onRetry(Attempt{Index: attempt, Error: err})
			}
			delay := backoff(attempt)
			if delay <= 0 {
				continue
			}
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}
		return nil
	}
	return last
}
