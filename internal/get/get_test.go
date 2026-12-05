package get_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/dowhaus/apprun-showcase/internal/get"
)

type mockFeed struct {
	items []get.Item
	err   error
}

func (m *mockFeed) Fetch(ctx context.Context, env string) ([]get.Item, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.items, nil
}

func TestNewValidation(t *testing.T) {
	if _, err := get.New(nil); err == nil {
		t.Fatal("expected error for nil feed")
	}
	if _, err := get.New(&mockFeed{}, get.WithLimit(-1)); err == nil {
		t.Fatal("expected error for negative limit")
	}
	if _, err := get.New(&mockFeed{}, nil); err != nil {
		t.Fatalf("unexpected error for nil option: %v", err)
	}
}

func TestListFiltersByTagLimitAndErrors(t *testing.T) {
	feed := &mockFeed{
		items: []get.Item{
			{ID: "1", Tag: "core", Value: "a"},
			{ID: "2", Tag: "media", Value: "b"},
			{ID: "3", Tag: "core", Value: "c"},
			{ID: "4", Tag: "core", Value: "d"},
		},
	}

	c, err := get.New(feed, get.WithTagFilter([]string{" ", "core"}), get.WithLimit(2))
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.List(context.Background(), "prod")
	if err != nil {
		t.Fatal(err)
	}
	want := []get.Item{
		{ID: "1", Tag: "core", Value: "a"},
		{ID: "3", Tag: "core", Value: "c"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.List(ctx, "prod"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	badFeed := &mockFeed{err: errors.New("upstream down")}
	c2, err := get.New(badFeed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c2.List(context.Background(), "prod"); err == nil {
		t.Fatal("expected fetch error")
	}
}

func TestSampleFeed(t *testing.T) {
	c, err := get.New(get.NewSampleFeed())
	if err != nil {
		t.Fatal(err)
	}
	items, err := c.List(context.Background(), "staging")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 4 {
		t.Fatalf("expected 4 sample items, got %d", len(items))
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := get.NewSampleFeed().Fetch(ctx, "staging"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
