package app

import (
	"context"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func planChangeMessages(before, after []string, cause string) []string {
	bSet := make(map[string]struct{}, len(before))
	for _, n := range before {
		bSet[n] = struct{}{}
	}
	aSet := make(map[string]struct{}, len(after))
	for _, n := range after {
		aSet[n] = struct{}{}
	}
	var out []string
	for _, n := range after {
		if _, ok := bSet[n]; !ok {
			out = append(out, "Added "+n+" · "+cause)
		}
	}
	for _, n := range before {
		if _, ok := aSet[n]; !ok {
			out = append(out, "Removed "+n+" · "+cause)
		}
	}
	return out
}

func (a *API) pathNamesBefore(ctx context.Context, profileID int64) []string {
	_, res, err := a.Service.PlanForProfile(ctx, profileID)
	if err != nil {
		return nil
	}
	return pathStepNames(res.Path)
}

func (a *API) snapshotAfterMutation(ctx context.Context, profileID int64, before []string, cause string, extra ...string) {
	_, res, err := a.Service.PlanForProfile(ctx, profileID)
	if err != nil {
		return
	}
	_ = a.Service.AfterMutation(ctx, profileID, KeysFromSteps(res.Path))
	msgs := planChangeMessages(before, pathStepNames(res.Path), cause)
	msgs = append(msgs, extra...)
	_ = a.Service.Store.AppendPlanEvents(ctx, profileID, msgs)
}

func (a *API) logAdvisorChange(ctx context.Context, profileID int64, message string) {
	_ = a.Service.Store.AppendPlanEvents(ctx, profileID, []string{message})
}

func ParseGapTargetLevel(raw string) learning.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "working":
		return learning.LevelWorking
	case "strong":
		return learning.LevelStrong
	default:
		return learning.LevelLearning
	}
}
