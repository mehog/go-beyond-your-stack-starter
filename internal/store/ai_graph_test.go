package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func TestCommitAIGraph(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	res, err := st.db.ExecContext(ctx, `
		INSERT INTO profiles (display_name, goal_type, goal_text, daily_budget_minutes) VALUES (?, 'project', ?, 20)`,
		"Test", "Learn things",
	)
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := res.LastInsertId()

	skills := []AIGraphSkill{
		{Name: "Git", TargetLevel: learning.LevelLearning},
		{Name: "Go", TargetLevel: learning.LevelWorking},
	}
	edges := []AIGraphEdge{{Before: "Git", After: "Go"}}
	claims := []AIGraphClaim{
		{Name: "Git", Level: learning.LevelWorking, Years: 2},
	}
	if err := st.CommitAIGraph(ctx, pid, skills, edges, claims); err != nil {
		t.Fatal(err)
	}
	state, err := st.LoadDashboard(ctx, pid)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Profile.UseAIGraph {
		t.Fatal("use_ai_graph expected")
	}
	if len(state.Requirements) != 2 {
		t.Fatalf("requirements %d", len(state.Requirements))
	}
	if len(state.CustomPrereqEdges) != 1 {
		t.Fatalf("edges %d", len(state.CustomPrereqEdges))
	}
	if len(state.ProfileSkills) != 1 {
		t.Fatalf("profile skills %+v", state.ProfileSkills)
	}
	var graphReqs int
	for _, r := range state.Requirements {
		if r.Key.CustomID != 0 {
			graphReqs++
		}
	}
	if graphReqs != 2 {
		t.Fatal("expected custom goal requirements only")
	}
}
