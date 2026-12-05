package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAppendPlanEventsCapsHistory(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "events.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pid, err := s.EnsureDemoProfile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 55; i++ {
		if err := s.AppendPlanEvents(ctx, pid, []string{"event"}); err != nil {
			t.Fatal(err)
		}
	}
	events, err := s.LoadPlanEvents(ctx, pid, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) > planEventCap {
		t.Fatalf("expected cap %d, got %d", planEventCap, len(events))
	}
}
