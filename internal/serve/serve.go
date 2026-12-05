// Package serve runs a periodic heartbeat loop until context cancellation.
package serve

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Summary records heartbeat counts and shutdown status for a serve run.
type Summary interface {
	Inc(name string)
	SetField(key string, val any)
}

// Ticker emits periodic timestamps until stopped.
type Ticker interface {
	C() <-chan time.Time
	Stop()
}

// Clock constructs Tickers for periodic scheduling.
type Clock interface {
	NewTicker(d time.Duration) Ticker
}

type realTicker struct{ t *time.Ticker }

func (r *realTicker) C() <-chan time.Time { return r.t.C }
func (r *realTicker) Stop()               { r.t.Stop() }

type realClock struct{}

// NewRealClock returns a Clock backed by time.NewTicker.
func NewRealClock() Clock { return realClock{} }

func (realClock) NewTicker(d time.Duration) Ticker {
	return &realTicker{t: time.NewTicker(d)}
}

// Option configures a Runner created by New.
type Option func(*runner)

// WithClock overrides the Clock used to create the heartbeat ticker.
func WithClock(clock Clock) Option {
	return func(r *runner) {
		if clock != nil {
			r.clock = clock
		}
	}
}

// Runner executes the heartbeat loop until ctx is cancelled.
type Runner interface {
	Run(ctx context.Context) error
}

type runner struct {
	interval time.Duration
	sum      Summary
	clock    Clock
}

// New constructs a serve Runner ticking every interval until context cancellation.
func New(interval time.Duration, sum Summary, opts ...Option) (Runner, error) {
	if interval <= 0 {
		return nil, fmt.Errorf("--interval must be positive, got %s", interval)
	}
	if sum == nil {
		return nil, errors.New("serve: summary must not be nil")
	}
	r := &runner{
		interval: interval,
		sum:      sum,
		clock:    NewRealClock(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r, nil
}

func (r *runner) Run(ctx context.Context) error {
	slog.Info("serve loop started (press Ctrl-C to stop)", "interval", r.interval)
	ticker := r.clock.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("shutdown signal received")
			r.sum.SetField("shutdown", "clean")
			return nil
		case <-ticker.C():
			r.sum.Inc("ticks")
			slog.Info("tick")
		}
	}
}
