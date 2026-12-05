// Package get fetches pending work items from an external or configured source.
package get

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dowhaus/sets"
)

// Item represents a single record retrieved from a source.
type Item struct {
	ID    string
	Tag   string
	Value string
}

// Feed retrieves raw records from a source.
type Feed interface {
	Fetch(ctx context.Context, env string) ([]Item, error)
}

// Option configures a Client created by New.
type Option func(*client)

// WithTagFilter restricts returned items to those matching any of the given tags.
func WithTagFilter(tags []string) Option {
	return func(c *client) {
		c.tags = sets.Make[string](len(tags))
		for _, t := range tags {
			t = strings.TrimSpace(t)
			if t != "" {
				c.tags.Add(t)
			}
		}
	}
}

// WithLimit caps the number of items returned when limit > 0.
func WithLimit(limit int) Option {
	return func(c *client) {
		c.limit = limit
	}
}

// Client fetches and filters items from an injected Feed.
type Client interface {
	List(ctx context.Context, env string) ([]Item, error)
}

type client struct {
	feed  Feed
	tags  sets.Set[string]
	limit int
}

// New constructs a Client backed by feed.
func New(feed Feed, opts ...Option) (Client, error) {
	if feed == nil {
		return nil, errors.New("get: feed must not be nil")
	}
	c := &client{feed: feed}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	if c.limit < 0 {
		return nil, fmt.Errorf("get: limit must be >= 0, got %d", c.limit)
	}
	return c, nil
}

func (c *client) List(ctx context.Context, env string) ([]Item, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	items, err := c.feed.Fetch(ctx, env)
	if err != nil {
		return nil, fmt.Errorf("get: fetch for %q: %w", env, err)
	}

	out := make([]Item, 0, len(items))
	for _, item := range items {
		if !c.tags.IsEmpty() && !c.tags.Contains(item.Tag) {
			continue
		}
		out = append(out, item)
		if c.limit > 0 && len(out) >= c.limit {
			break
		}
	}
	return out, nil
}

type sampleFeed struct{}

// NewSampleFeed returns an in-memory Feed for local showcase runs.
func NewSampleFeed() Feed { return sampleFeed{} }

func (sampleFeed) Fetch(ctx context.Context, env string) ([]Item, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []Item{
		{ID: "item-1", Tag: "core", Value: env + ":alpha"},
		{ID: "item-2", Tag: "media", Value: env + ":beta"},
		{ID: "item-3", Tag: "core", Value: env + ":gamma"},
		{ID: "item-4", Tag: "backup", Value: env + ":delta"},
	}, nil
}
