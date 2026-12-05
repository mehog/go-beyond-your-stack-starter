package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func TestSeedAndReloadAfterRestart(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	s1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	id, err := s1.EnsureDemoProfile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_ = s1.Close()

	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()

	st, err := s2.LoadDashboard(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if st.Profile.GoalText == "" {
		t.Fatal("missing goal")
	}
	if len(st.Requirements) < 4 {
		t.Fatalf("expected requirements, got %d", len(st.Requirements))
	}
	key := learning.GraphKey(1)
	if _, ok := st.ProfileSkills[key]; !ok {
		t.Fatal("missing PHP skill")
	}
}

func TestResetDemoClearsWaiversAndReseeds(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	id, err := s.EnsureDemoProfile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.WaiveGraphSkill(ctx, id, 13); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteStep(ctx, id, learning.GraphKey(233)); err != nil {
		t.Fatal(err)
	}

	newID, err := s.ResetDemo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if newID == 0 {
		t.Fatal("expected profile id")
	}

	st, err := s.LoadDashboard(ctx, newID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Profile.DisplayName != "Demo Developer" {
		t.Fatalf("unexpected name %q", st.Profile.DisplayName)
	}
	if len(st.Waivers) != 0 {
		t.Fatalf("expected no waivers, got %d", len(st.Waivers))
	}
	if len(st.Completions) != 0 {
		t.Fatalf("expected no completions, got %d", len(st.Completions))
	}
	if len(st.Requirements) < 5 {
		t.Fatalf("expected seeded requirements, got %d", len(st.Requirements))
	}
}
