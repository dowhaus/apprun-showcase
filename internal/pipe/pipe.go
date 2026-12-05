// Package pipe transforms piped input lines and records summary counts.
package pipe

import (
	"context"
	"errors"
	"strings"
)

// Summary records transformed lines and counts for a pipe run.
type Summary interface {
	SetField(key string, val any)
	Inc(name string)
	AddLine(line string)
}

// Option configures a Runner created by New.
type Option func(*runner)

// WithUpper converts non-empty lines to uppercase.
func WithUpper(enabled bool) Option {
	return func(r *runner) { r.upper = enabled }
}

// Runner processes input lines and populates a Summary.
type Runner interface {
	Run(ctx context.Context, lines []string) error
}

type runner struct {
	sum   Summary
	upper bool
}

// New constructs a pipe Runner backed by sum.
func New(sum Summary, opts ...Option) (Runner, error) {
	if sum == nil {
		return nil, errors.New("pipe: summary must not be nil")
	}
	r := &runner{sum: sum}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r, nil
}

func (r *runner) Run(ctx context.Context, lines []string) error {
	r.sum.SetField("upper", r.upper)
	for _, line := range lines {
		if err := ctx.Err(); err != nil {
			return err
		}
		out := strings.TrimSpace(line)
		if out == "" {
			continue
		}
		if r.upper {
			out = strings.ToUpper(out)
		}
		r.sum.Inc("lines")
		r.sum.AddLine(out)
	}
	return nil
}
