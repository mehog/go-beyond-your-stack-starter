package app

import (
	"os"
	"strings"
)

func DemoResetEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("DEMO_RESET")))
	return v != "0" && v != "false"
}
