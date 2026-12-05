package serve_test

import (
	"context"
	"testing"
	"time"

	"github.com/dowhaus/apprun-showcase/internal/serve"
)

type mockTicker struct {
	ch      chan time.Time
	stopped bool
}

func (m *mockTicker) C() <-chan time.Time { return m.ch }
func (m *mockTicker) Stop()               { m.stopped = true }

type mockClock struct {
	ticker *mockTicker
}

func (c *mockClock) NewTicker(time.Duration) serve.Ticker { return c.ticker }

type mockSummary struct {
	fields   map[string]any
	counters map[string]int64
}

func newMockSummary() *mockSummary {
	return &mockSummary{
		fields:   make(map[string]any),
		counters: make(map[string]int64),
	}
}

func (m *mockSummary) Inc(name string)              { m.counters[name]++ }
func (m *mockSummary) SetField(key string, val any) { m.fields[key] = val }

func TestNewValidation(t *testing.T) {
	sum := newMockSummary()
	if _, err := serve.New(0, sum); err == nil {
		t.Fatal("expected error for non-positive interval")
	}
	if _, err := serve.New(time.Millisecond, nil); err == nil {
		t.Fatal("expected error for nil summary")
	}
}

func TestRunTicksAndShutdown(t *testing.T) {
	tick := &mockTicker{ch: make(chan time.Time)}
	sum := newMockSummary()

	r, err := serve.New(time.Second, sum, nil, serve.WithClock(&mockClock{ticker: tick}))
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	tick.ch <- time.Now()
	tick.ch <- time.Now()
	cancel()

	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !tick.stopped || sum.fields["shutdown"] != "clean" || sum.counters["ticks"] != 2 {
		t.Fatalf("unexpected serve outcome: stopped=%v sum=%+v", tick.stopped, sum)
	}

	// Cover NewRealClock directly.
	realSum := newMockSummary()
	realRunner, err := serve.New(time.Millisecond, realSum, serve.WithClock(serve.NewRealClock()))
	if err != nil {
		t.Fatal(err)
	}
	rCtx, rCancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer rCancel()
	if err := realRunner.Run(rCtx); err != nil {
		t.Fatal(err)
	}
}
