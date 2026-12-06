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

func TestAIPoweredGraph(t *testing.T) {
	if AIPoweredGraph() {
		t.Fatal("default should be off")
	}
	t.Setenv("AI_POWERED_GRAPH", "0")
	if AIPoweredGraph() {
		t.Fatal("0 should be off")
	}
	t.Setenv("AI_POWERED_GRAPH", "true")
	if !AIPoweredGraph() {
		t.Fatal("true should be on")
	}
	t.Setenv("AI_POWERED_GRAPH", "1")
	if !AIPoweredGraph() {
		t.Fatal("1 should be on")
	}
}
