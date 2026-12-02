package rdwtest

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// DefaultStart is the time a FakeClock reports until SetNow is called.
const DefaultStart int64 = 1_700_000_000

// FakeClock is an rdw.Clock that records the requested sleeps instead of
// sleeping. It is safe for concurrent use.
type FakeClock struct {
	now    time.Time
	sleeps []time.Duration
	mu     sync.Mutex
}

// NewFakeClock creates a clock without recorded sleeps, starting at unix time 1700000000.
func NewFakeClock() *FakeClock {
	return &FakeClock{now: time.Unix(DefaultStart, 0)}
}

// NewFakeClockAt creates a clock that reports the given time.
func NewFakeClockAt(now time.Time) *FakeClock {
	return &FakeClock{now: now}
}

// SetNow sets the time reported by Now.
func (c *FakeClock) SetNow(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.now = now
}

// Now returns the fake time.
func (c *FakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.now
}

// Sleep records d and advances the fake time by d without blocking. It
// returns the context error when ctx is already done.
func (c *FakeClock) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("sleeping: %w", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.sleeps = append(c.sleeps, d)
	c.now = c.now.Add(d)

	return nil
}

// SleepCalls returns the recorded sleeps in call order.
func (c *FakeClock) SleepCalls() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()

	calls := make([]time.Duration, len(c.sleeps))
	copy(calls, c.sleeps)

	return calls
}
