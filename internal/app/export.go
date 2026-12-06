package app

import (
	"context"
	"fmt"
	"strings"
)

func (a *API) ExportMarkdown(ctx context.Context, profileID int64) (string, error) {
	d, err := a.LoadDashboard(ctx, profileID)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Learning path — %s\n\n", d.Profile.DisplayName)
	fmt.Fprintf(&b, "**Goal:** %s\n\n", d.Profile.GoalText)
	if d.PlanError != "" {
		fmt.Fprintf(&b, "> Plan error: %s\n\n", d.PlanError)
	}
	fmt.Fprintf(&b, "## Gap\n\n")
	if len(d.Gap) == 0 {
		b.WriteString("No gaps.\n\n")
	} else {
		for _, g := range d.Gap {
			fmt.Fprintf(&b, "- %s (%s → %s)\n", g.Name, g.CurrentLevel, g.TargetLevel)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "## Path\n\n")
	for i, step := range d.Path {
		mark := " "
		if step.Completed {
			mark = "x"
		}
		fmt.Fprintf(&b, "%d. [%s] **%s** — %d min\n", i+1, mark, step.Name, step.Minutes)
	}
	return b.String(), nil
}
