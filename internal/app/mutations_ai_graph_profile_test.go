package app

import (
	"context"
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
