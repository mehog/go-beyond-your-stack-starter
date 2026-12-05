package learning

import (
	"slices"
	"testing"
)

func TestGoalTemplateRequirements_distinctByType(t *testing.T) {
	roleIDs, ok := GoalTemplateGraphIDs("role")
	if !ok {
		t.Fatal("role template")
	}
	if !slices.Contains(roleIDs, 71) {
		t.Fatalf("role template missing microservices: %v", roleIDs)
	}
	newStackIDs, ok := GoalTemplateGraphIDs("new_stack")
	if !ok {
		t.Fatal("new_stack template")
	}
	if !slices.Contains(newStackIDs, 70) {
		t.Fatalf("new_stack missing GraphQL: %v", newStackIDs)
	}
	projectIDs, _ := GoalTemplateGraphIDs("project")
	if slices.Contains(projectIDs, 71) {
		t.Fatal("project template should not include microservices")
	}
}
