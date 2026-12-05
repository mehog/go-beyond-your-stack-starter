package app

import (
	"context"
	"testing"
)

func TestUpdateProfileForcesCannedGoalWhenAIDisabled(t *testing.T) {
	t.Setenv("ADVISOR_MODE", "static")
	t.Setenv("LLM_API_KEY", "")

	ctx := context.Background()
	apiApp := testAdvisorAPI(t)
	if err := apiApp.UpdateProfile(ctx, ProfileUpdate{
		DisplayName:        "User",
		GoalType:           "project",
		GoalText:           "Learn Rust",
		DailyBudgetMinutes: 20,
	}); err != nil {
		t.Fatal(err)
	}
	st, err := apiApp.Service.LoadProfileState(ctx, apiApp.ProfileID)
	if err != nil {
		t.Fatal(err)
	}
	want := "Build a production-ready Go HTTP API"
	if st.Profile.GoalText != want {
		t.Fatalf("goal text %q want %q", st.Profile.GoalText, want)
	}
}
