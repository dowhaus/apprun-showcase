package set_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dowhaus/apprun-showcase/internal/get"
	"github.com/dowhaus/apprun-showcase/internal/set"
)

type mockSink struct {
	written []get.Item
	err     error
}

func (m *mockSink) Write(ctx context.Context, item get.Item) error {
	if m.err != nil {
		return m.err
	}
	m.written = append(m.written, item)
	return nil
}

func TestNewValidation(t *testing.T) {
	if _, err := set.New(nil); err == nil {
		t.Fatal("expected error for nil sink")
	}
}

func TestApplyDefaultDryRunAndUpdateWrite(t *testing.T) {
	item := get.Item{ID: "x1", Tag: "core", Value: "prod:v1"}

	sink := &mockSink{}
	dryClient, err := set.New(sink)
	if err != nil {
		t.Fatal(err)
	}
	res, err := dryClient.Apply(context.Background(), item)
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "dry-run" || len(sink.written) != 0 {
		t.Fatalf("default dry-run should not write: res=%+v written=%d", res, len(sink.written))
	}

	liveClient, err := set.New(sink, set.WithUpdate(true))
	if err != nil {
		t.Fatal(err)
	}
	res, err = liveClient.Apply(context.Background(), item)
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "applied" || len(sink.written) != 1 {
		t.Fatalf("update apply failed: res=%+v written=%d", res, len(sink.written))
	}
}

func TestApplyErrorsAndWriterSink(t *testing.T) {
	item := get.Item{ID: "x2", Tag: "media", Value: "val"}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c, _ := set.New(&mockSink{})
	if _, err := c.Apply(ctx, item); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	failing, _ := set.New(&mockSink{err: errors.New("disk full")}, set.WithUpdate(true))
	if _, err := failing.Apply(context.Background(), item); err == nil {
		t.Fatal("expected write error")
	}

	var buf bytes.Buffer
	ws := set.NewWriterSink(&buf)
	live, _ := set.New(ws, set.WithUpdate(true))
	if _, err := live.Apply(context.Background(), item); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "x2\tmedia\tval") {
		t.Fatalf("unexpected writer sink output: %q", buf.String())
	}
	if err := ws.Write(ctx, item); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on writer sink, got %v", err)
	}
	if err := set.NewWriterSink(nil).Write(context.Background(), item); err == nil {
		t.Fatal("expected error for nil writer")
	}
	if _, err := set.New(ws, nil); err != nil {
		t.Fatalf("unexpected error with nil option: %v", err)
	}
}
