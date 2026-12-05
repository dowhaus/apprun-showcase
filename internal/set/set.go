// Package set applies items to a target sink.
package set

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/dowhaus/apprun-showcase/internal/get"
)

// Sink writes applied items to a destination.
type Sink interface {
	Write(ctx context.Context, item get.Item) error
}

// Result reports the outcome of applying a single item.
type Result struct {
	ItemID  string
	Action  string // applied | dry-run
	Summary string
}

// Option configures a Client created by New.
type Option func(*client)

// WithUpdate enables calling Sink.Write; when false (the default), Apply runs in dry-run mode.
func WithUpdate(enabled bool) Option {
	return func(c *client) { c.update = enabled }
}

// Client applies items into a Sink.
type Client interface {
	Apply(ctx context.Context, item get.Item) (Result, error)
}

type client struct {
	sink   Sink
	update bool
}

// New constructs a Client writing to sink.
func New(sink Sink, opts ...Option) (Client, error) {
	if sink == nil {
		return nil, errors.New("set: sink must not be nil")
	}
	c := &client{sink: sink}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c, nil
}

func (c *client) Apply(ctx context.Context, item get.Item) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if c.update {
		if err := c.sink.Write(ctx, item); err != nil {
			return Result{}, fmt.Errorf("set: write %s: %w", item.ID, err)
		}
		return Result{
			ItemID:  item.ID,
			Action:  "applied",
			Summary: fmt.Sprintf("applied %s (%s)", item.ID, item.Value),
		}, nil
	}
	slog.Info("would apply item", "id", item.ID, "tag", item.Tag, "value", item.Value)
	return Result{
		ItemID:  item.ID,
		Action:  "dry-run",
		Summary: fmt.Sprintf("would apply %s (%s)", item.ID, item.Value),
	}, nil
}

type writerSink struct {
	w io.Writer
}

// NewWriterSink returns a Sink that records applied items to w.
func NewWriterSink(w io.Writer) Sink {
	return &writerSink{w: w}
}

func (s *writerSink) Write(ctx context.Context, item get.Item) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.w == nil {
		return errors.New("set: writer must not be nil")
	}
	_, err := fmt.Fprintf(s.w, "%s\t%s\t%s\n", item.ID, item.Tag, strings.TrimSpace(item.Value))
	return err
}
