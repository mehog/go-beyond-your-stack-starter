package app

import (
	"os"
	"strings"
)

func DemoResetEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("DEMO_RESET")))
	return v != "0" && v != "false"
}

func envBoolTrue(name string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(name)))
	return v == "1" || v == "true"
}

// AIPoweredGraph enables AI-suggested per-profile skill graphs and onboarding skills step.
func AIPoweredGraph() bool {
	return envBoolTrue("AI_POWERED_GRAPH")
}

// AIGoalEnabled is true when a live LLM advisor is configured (http mode + API key).
func AIGoalEnabled() bool {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("ADVISOR_MODE")))
	if mode != "http" {
		return false
	}
	return strings.TrimSpace(os.Getenv("LLM_API_KEY")) != ""
}
