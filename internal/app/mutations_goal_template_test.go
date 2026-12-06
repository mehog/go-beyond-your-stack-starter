package app

import (
	"context"
	"slices"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func graphIDsFromRequirements(reqs []learning.Requirement) []int64 {
	ids := make([]int64, 0, len(reqs))
	for _, r := range reqs {
		if r.Key.GraphID != 0 {
			ids = append(ids, r.Key.GraphID)
		}
	}
	slices.Sort(ids)
	return ids
}

func TestApplyGoalTemplate_swapsRequirements(t *testing.T) {
	ctx := context.Background()
	apiApp, profileID := testAdvisorAPI(t)

	stBefore, err := apiApp.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(graphIDsFromRequirements(stBefore.Requirements), 52) {
		t.Fatalf("expected project seed, got %v", graphIDsFromRequirements(stBefore.Requirements))
	}

	if err := apiApp.UpdateProfile(ctx, profileID, ProfileUpdate{
		DisplayName:        "Role User",
		GoalType:           "role",
		GoalText:           "Staff backend engineer",
		DailyBudgetMinutes: 25,
		ApplyGoalTemplate:  true,
	}); err != nil {
		t.Fatal(err)
	}
	st, err := apiApp.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := learning.GoalTemplateGraphIDs("role")
	got := graphIDsFromRequirements(st.Requirements)
	if !slices.Equal(got, want) {
		t.Fatalf("requirements got %v want %v", got, want)
	}
	if !slices.Contains(got, 71) {
		t.Fatal("role template should include microservices")
	}

	_, res, err := apiApp.Service.PlanForProfile(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	if !gapContainsGraph(res.Gap, 71) {
		t.Fatal("expected microservices in gap for role template")
	}
}

func TestApplyGoalTemplate_newStack(t *testing.T) {
	ctx := context.Background()
	apiApp, profileID := testAdvisorAPI(t)
	if err := apiApp.UpdateProfile(ctx, profileID, ProfileUpdate{
		DisplayName:        "Stretch",
		GoalType:           "new_stack",
		GoalText:           "Learn GraphQL",
		DailyBudgetMinutes: 20,
		ApplyGoalTemplate:  true,
	}); err != nil {
		t.Fatal(err)
	}
	want, _ := learning.GoalTemplateGraphIDs("new_stack")
	st, err := apiApp.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	got := graphIDsFromRequirements(st.Requirements)
	if !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	_, res, err := apiApp.Service.PlanForProfile(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	if !gapContainsGraph(res.Gap, 70) {
		t.Fatal("expected GraphQL in gap")
	}
}

func TestApplyGoalTemplate_false_leavesRequirements(t *testing.T) {
	ctx := context.Background()
	apiApp, profileID := testAdvisorAPI(t)
	stBefore, err := apiApp.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	before := graphIDsFromRequirements(stBefore.Requirements)

	if err := apiApp.UpdateProfile(ctx, profileID, ProfileUpdate{
		DisplayName:        "Label only",
		GoalType:           "new_stack",
		GoalText:           "Would swap if applied",
		DailyBudgetMinutes: 30,
		ApplyGoalTemplate:  false,
	}); err != nil {
		t.Fatal(err)
	}
	st, err := apiApp.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	after := graphIDsFromRequirements(st.Requirements)
	if !slices.Equal(before, after) {
		t.Fatalf("requirements changed: before %v after %v", before, after)
	}
	if st.Profile.GoalType != "new_stack" {
		t.Fatalf("profile type should update: %+v", st.Profile)
	}
}

func gapContainsGraph(gap []learning.PathStep, graphID int64) bool {
	key := learning.GraphKey(graphID)
	for _, step := range gap {
		if step.Key == key {
			return true
		}
	}
	return false
}
