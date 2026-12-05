package app

import (
	"os"
	"strings"
)

func DemoResetEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("DEMO_RESET")))
	return v != "0" && v != "false"
}

// AIGoalEnabled is true when a live LLM advisor is configured (http mode + API key).
func AIGoalEnabled() bool {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("ADVISOR_MODE")))
	if mode != "http" {
		return false
	}
	return strings.TrimSpace(os.Getenv("LLM_API_KEY")) != ""
}
