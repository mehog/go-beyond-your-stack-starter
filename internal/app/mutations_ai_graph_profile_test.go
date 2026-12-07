package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

func TestUpdateProfile_keepsGoalTextWhenAIPoweredButNotUseAIGraph(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "1")
	t.Setenv("ADVISOR_MODE", "static")

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	tax, _ := learning.LoadTaxonomy()
	pg, _ := learning.NewPrerequisiteGraph(learning.DefaultPrerequisites())
	apiApp := &API{
		Service: &Service{Store: st, Taxonomy: tax, Prereqs: pg, Advisor: &advisor.StaticAdvisor{}},
	}

	pid, err := st.RegisterAccount(ctx, "user@example.com")
	if err != nil {
		t.Fatal(err)
	}
	custom := "My unique goal phrase"
	if err := apiApp.UpdateProfile(ctx, pid, ProfileUpdate{
		DisplayName:        "User",
		GoalType:           "project",
		GoalText:           custom,
		DailyBudgetMinutes: 30,
	}); err != nil {
		t.Fatal(err)
	}
	st2, err := st.LoadDashboard(ctx, pid)
	if err != nil {
		t.Fatal(err)
	}
	text, _ := learning.GoalTemplateText("project")
	if st2.Profile.GoalText != text {
		t.Fatalf("expected template overwrite %q got %q", text, st2.Profile.GoalText)
	}
}

// Welcome flow with AI graph: graph is committed first, then the profile save keeps the goal text.
func TestUpdateProfile_keepsValidatedGoalAfterAIGraphCommit(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "1")
	t.Setenv("ADVISOR_MODE", "static")
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	tax, _ := learning.LoadTaxonomy()
	pg, _ := learning.NewPrerequisiteGraph(learning.DefaultPrerequisites())
	d := &fakeDecider{answers: answers(0.95, "new_stack", 0.9, map[string]float64{"new_stack": 0.9}, 1.5)}
	apiApp := &API{
		Service: &Service{Store: st, Taxonomy: tax, Prereqs: pg, Advisor: &advisor.StaticAdvisor{}},
		Decider: d,
	}
	pid, err := st.RegisterAccount(ctx, "rust@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := apiApp.CommitGraph(ctx, pid, GraphCommitInput{
		Skills: []GraphSkillDTO{{Name: "Rust basics", TargetLevel: "working"}},
	}); err != nil {
		t.Fatal(err)
	}
	goal := "Learn Rust for systems programming"
	if err := apiApp.UpdateProfile(ctx, pid, ProfileUpdate{
		DisplayName: "User", GoalType: "new_stack", GoalText: goal, DailyBudgetMinutes: 30,
	}); err != nil {
		t.Fatal(err)
	}
	got, _ := st.LoadDashboard(ctx, pid)
	if got.Profile.GoalText != goal {
		t.Fatalf("goal text overwritten: %q", got.Profile.GoalText)
	}
	if d.calls != 1 {
		t.Fatalf("expected one decisions call, got %d", d.calls)
	}

	d.answers = answers(0.05, "other", 0.9, map[string]float64{"other": 0.9}, 0)
	err = apiApp.UpdateProfile(ctx, pid, ProfileUpdate{
		DisplayName: "User", GoalType: "new_stack", GoalText: "Bake a chocolate cake for mom", DailyBudgetMinutes: 30,
	})
	var rejected *GoalRejectedError
	if !errors.As(err, &rejected) {
		t.Fatalf("want rejection on profile edit, got %v", err)
	}
}
