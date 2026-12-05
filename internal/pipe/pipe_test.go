package pipe_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/dowhaus/apprun-showcase/internal/pipe"
)

type mockSummary struct {
	fields   map[string]any
	counters map[string]int64
	lines    []string
}

func newMockSummary() *mockSummary {
	return &mockSummary{
		fields:   make(map[string]any),
		counters: make(map[string]int64),
	}
}

func (m *mockSummary) SetField(key string, val any) { m.fields[key] = val }
func (m *mockSummary) Inc(name string)              { m.counters[name]++ }
func (m *mockSummary) AddLine(line string)          { m.lines = append(m.lines, line) }

func TestNewValidation(t *testing.T) {
	if _, err := pipe.New(nil); err == nil {
		t.Fatal("expected error for nil summary")
	}
}

func TestRunTransformsAndContextCancel(t *testing.T) {
	sum := newMockSummary()
	r, err := pipe.New(sum, nil, pipe.WithUpper(true))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), []string{" alpha ", "", "beta"}); err != nil {
		t.Fatal(err)
	}
	if sum.counters["lines"] != 2 || sum.fields["upper"] != true || !reflect.DeepEqual(sum.lines, []string{"ALPHA", "BETA"}) {
		t.Fatalf("unexpected pipe summary: %+v", sum)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r.Run(ctx, []string{"gamma"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
