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
