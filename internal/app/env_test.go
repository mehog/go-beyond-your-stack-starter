package app

import (
	"testing"
)

func TestAIGoalEnabled(t *testing.T) {
	t.Setenv("ADVISOR_MODE", "static")
	t.Setenv("LLM_API_KEY", "x")
	if AIGoalEnabled() {
		t.Fatal("static should not enable AI goals")
	}
	t.Setenv("ADVISOR_MODE", "http")
	t.Setenv("LLM_API_KEY", "")
	if AIGoalEnabled() {
		t.Fatal("http without key should not enable AI goals")
	}
	t.Setenv("LLM_API_KEY", "secret")
	if !AIGoalEnabled() {
		t.Fatal("http with key should enable AI goals")
	}
}
