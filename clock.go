package rdw

import (
	"context"
	"fmt"
	"time"
)

// Clock is the source of sleeping and time, injectable so tests do not have to wait.
type Clock interface {
	// Sleep waits for d or until ctx is done, in which case it returns the context error.
	Sleep(ctx context.Context, d time.Duration) error
	// Now returns the current time, used to resolve Retry-After dates and Stats.LastRequestAt.
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return fmt.Errorf("sleeping: %w", ctx.Err())
	case <-timer.C:
		return nil
	}
}

func (systemClock) Now() time.Time {
	return time.Now()
}
