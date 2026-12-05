package sync_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dowhaus/apprun-showcase/internal/get"
	"github.com/dowhaus/apprun-showcase/internal/set"
	"github.com/dowhaus/apprun-showcase/internal/sync"
)

type mockGetter struct {
	items []get.Item
	err   error
}

func (m *mockGetter) List(ctx context.Context, env string) ([]get.Item, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.items, nil
}

type mockSetter struct {
	applyFn func(context.Context, get.Item) (set.Result, error)
}

func (m *mockSetter) Apply(ctx context.Context, item get.Item) (set.Result, error) {
	return m.applyFn(ctx, item)
}

type mockSummary struct {
	fields   map[string]any
	counters map[string]int64
	lines    []string
	errs     []error
}

func newMockSummary() *mockSummary {
	return &mockSummary{
		fields:   make(map[string]any),
		counters: make(map[string]int64),
	}
}

func (m *mockSummary) SetField(key string, val any)    { m.fields[key] = val }
func (m *mockSummary) SetCounter(name string, n int64) { m.counters[name] = n }
func (m *mockSummary) Inc(name string)                 { m.counters[name]++ }
func (m *mockSummary) AddLine(line string)             { m.lines = append(m.lines, line) }
func (m *mockSummary) AddError(err error)              { m.errs = append(m.errs, err) }

func TestNewValidation(t *testing.T) {
	g := &mockGetter{}
	s := &mockSetter{}
	sum := newMockSummary()

	if _, err := sync.New(nil, s, sum); err == nil {
		t.Fatal("expected error for nil getter")
	}
	if _, err := sync.New(g, nil, sum); err == nil {
		t.Fatal("expected error for nil setter")
	}
	if _, err := sync.New(g, s, nil); err == nil {
		t.Fatal("expected error for nil summary")
	}
	if _, err := sync.New(g, s, sum, sync.WithDelay(-time.Millisecond)); err == nil {
		t.Fatal("expected error for negative delay")
	}
	if _, err := sync.New(g, s, sum, sync.WithCrashAfter(-1)); err == nil {
		t.Fatal("expected error for negative crash-after")
	}
}

func TestRunSuccessAndDelay(t *testing.T) {
	items := []get.Item{
		{ID: "1", Tag: "core", Value: "prod:a"},
		{ID: "2", Tag: "media", Value: "prod:b"},
	}
	sum := newMockSummary()
	r, err := sync.New(
		&mockGetter{items: items},
		&mockSetter{applyFn: func(ctx context.Context, item get.Item) (set.Result, error) {
			return set.Result{ItemID: item.ID, Action: "applied", Summary: "applied " + item.ID}, nil
		}},
		sum,
		nil,
		sync.WithUpdate(true),
		sync.WithTags([]string{"core"}),
		sync.WithDelay(time.Millisecond),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), "prod"); err != nil {
		t.Fatal(err)
	}
	if sum.counters["fetched"] != 2 || sum.counters["applied"] != 2 || sum.fields["env"] != "prod" || sum.fields["update"] != true {
		t.Fatalf("unexpected summary: %+v", sum)
	}
}

func TestRunErrorsCancellationAndPanic(t *testing.T) {
	// List error.
	r1, _ := sync.New(&mockGetter{err: errors.New("list fail")}, &mockSetter{}, newMockSummary())
	if err := r1.Run(context.Background(), "dev"); err == nil {
		t.Fatal("expected list error")
	}

	// Context already cancelled before item.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	sum2 := newMockSummary()
	r2, _ := sync.New(&mockGetter{items: []get.Item{{ID: "1"}}}, &mockSetter{}, sum2)
	if err := r2.Run(ctx, "dev"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	// Context cancelled while waiting on delay timer.
	ctx3, cancel3 := context.WithCancel(context.Background())
	go func() {
		time.Sleep(5 * time.Millisecond)
		cancel3()
	}()
	r3, _ := sync.New(&mockGetter{items: []get.Item{{ID: "1"}}}, &mockSetter{}, newMockSummary(), sync.WithDelay(time.Second))
	if err := r3.Run(ctx3, "dev"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled during delay, got %v", err)
	}

	// Setter Apply failure.
	sum4 := newMockSummary()
	r4, _ := sync.New(
		&mockGetter{items: []get.Item{{ID: "1"}}},
		&mockSetter{applyFn: func(context.Context, get.Item) (set.Result, error) {
			return set.Result{}, errors.New("apply fail")
		}},
		sum4,
	)
	if err := r4.Run(context.Background(), "dev"); err == nil || sum4.counters["failed"] != 1 || len(sum4.errs) != 1 {
		t.Fatalf("expected apply error tracking, err=%v sum=%+v", err, sum4)
	}

	// Simulated panic via crash-after.
	r5, _ := sync.New(
		&mockGetter{items: []get.Item{{ID: "1"}}},
		&mockSetter{applyFn: func(context.Context, get.Item) (set.Result, error) {
			return set.Result{ItemID: "1", Action: "dry-run", Summary: "would apply"}, nil
		}},
		newMockSummary(),
		sync.WithCrashAfter(1),
	)
	defer func() {
		if rec := recover(); rec == nil {
			t.Fatal("expected panic from crash-after")
		}
	}()
	_ = r5.Run(context.Background(), "dev")
}
