// Package sync orchestrates fetching items from get and applying them to set.
package sync

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/dowhaus/apprun-showcase/internal/get"
	"github.com/dowhaus/apprun-showcase/internal/set"
)

// Summary records execution metrics and messages for a sync run.
type Summary interface {
	SetField(key string, val any)
	SetCounter(name string, n int64)
	Inc(name string)
	AddLine(line string)
	AddError(err error)
}

// Option configures a Runner created by New.
type Option func(*runner)

// WithUpdate records whether writes are enabled (vs default dry-run mode).
func WithUpdate(enabled bool) Option {
	return func(r *runner) { r.update = enabled }
}

// WithTags records the configured tag filter for logging.
func WithTags(tags []string) Option {
	return func(r *runner) { r.tags = append([]string(nil), tags...) }
}

// WithDelay configures the simulated work delay per item.
func WithDelay(d time.Duration) Option {
	return func(r *runner) { r.delay = d }
}

// WithCrashAfter causes Run to panic after processing n items (0 disables).
func WithCrashAfter(n int) Option {
	return func(r *runner) { r.crashAfter = n }
}

// Runner executes a sync pass for an environment.
type Runner interface {
	Run(ctx context.Context, env string) error
}

type runner struct {
	getter     get.Client
	setter     set.Client
	sum        Summary
	update     bool
	tags       []string
	delay      time.Duration
	crashAfter int
}

// New constructs a sync Runner with required get, set, and summary dependencies.
func New(getter get.Client, setter set.Client, sum Summary, opts ...Option) (Runner, error) {
	if getter == nil {
		return nil, errors.New("sync: getter must not be nil")
	}
	if setter == nil {
		return nil, errors.New("sync: setter must not be nil")
	}
	if sum == nil {
		return nil, errors.New("sync: summary must not be nil")
	}
	r := &runner{
		getter: getter,
		setter: setter,
		sum:    sum,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	if r.delay < 0 {
		return nil, fmt.Errorf("--delay must be >= 0, got %s", r.delay)
	}
	if r.crashAfter < 0 {
		return nil, fmt.Errorf("--crash-after must be >= 0, got %d", r.crashAfter)
	}
	return r, nil
}

func (r *runner) Run(ctx context.Context, env string) error {
	slog.Info("starting sync", "env", env, "update", r.update, "tags", r.tags)
	r.sum.SetField("env", env)
	r.sum.SetField("update", r.update)

	items, err := r.getter.List(ctx, env)
	if err != nil {
		return err
	}
	r.sum.SetCounter("fetched", int64(len(items)))

	for i, item := range items {
		if err := ctx.Err(); err != nil {
			r.sum.AddLine("cancelled mid-batch")
			return err
		}
		if r.delay > 0 {
			timer := time.NewTimer(r.delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				r.sum.AddLine("cancelled mid-batch")
				return ctx.Err()
			case <-timer.C:
			}
		}

		res, err := r.setter.Apply(ctx, item)
		if err != nil {
			r.sum.Inc("failed")
			r.sum.AddError(err)
			return err
		}
		r.sum.Inc(res.Action)
		r.sum.AddLine(res.Summary)

		if r.crashAfter > 0 && i+1 >= r.crashAfter {
			panic(fmt.Sprintf("simulated crash after %d item(s)", i+1))
		}
	}

	return nil
}
