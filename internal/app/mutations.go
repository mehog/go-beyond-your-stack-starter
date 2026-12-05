package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

type ProfileUpdate struct {
	DisplayName        string `json:"displayName"`
	GoalType           string `json:"goalType"`
	GoalText           string `json:"goalText"`
	DailyBudgetMinutes int    `json:"dailyBudgetMinutes"`
}

func ParseGoalType(raw string) (string, bool) {
	switch raw {
	case "role", "project", "new_stack":
		return raw, true
	default:
		return "", false
	}
}

func (a *API) UpdateProfile(ctx context.Context, in ProfileUpdate) error {
	budget := in.DailyBudgetMinutes
	if budget <= 0 {
		budget = 20
	}
	p := store.Profile{
		ID:                 a.ProfileID,
		DisplayName:        strings.TrimSpace(in.DisplayName),
		GoalType:           in.GoalType,
		GoalText:           strings.TrimSpace(in.GoalText),
		DailyBudgetMinutes: budget,
	}
	if p.DisplayName == "" || p.GoalText == "" {
		return errors.New("name and goal are required")
	}
	if _, ok := ParseGoalType(p.GoalType); !ok {
		return errors.New("invalid goal type")
	}
	return a.Service.Store.UpdateProfile(ctx, p)
}

func (a *API) AddGapRequirement(ctx context.Context, graphSkillID int64) error {
	if graphSkillID == 0 {
		return errors.New("graphSkillId required")
	}
	if err := a.Service.Store.AddGraphRequirement(ctx, a.ProfileID, graphSkillID, learning.LevelLearning); err != nil {
		return err
	}
	a.maybeSnapshot(ctx)
	return nil
}

func (a *API) WaiveGapSkill(ctx context.Context, graphSkillID int64) error {
	if graphSkillID == 0 {
		return errors.New("graphSkillId required")
	}
	st, err := a.Service.LoadProfileState(ctx, a.ProfileID)
	if err != nil {
		return err
	}
	key := learning.GraphKey(graphSkillID)
	if err := a.Service.ValidateWaive(st, key); err != nil {
		return err
	}
	if err := a.Service.Store.WaiveGraphSkill(ctx, a.ProfileID, graphSkillID); err != nil {
		return err
	}
	a.maybeSnapshot(ctx)
	return nil
}

func (a *API) CompletePathStep(ctx context.Context, skillKey string) error {
	key, err := learning.ParseSkillKey(skillKey)
	if err != nil {
		return err
	}
	if err := a.Service.Store.CompleteStep(ctx, a.ProfileID, key); err != nil {
		return err
	}
	a.maybeSnapshot(ctx)
	return nil
}

func (a *API) ResetDemo(ctx context.Context) (int64, error) {
	if !a.DemoResetEnabled {
		return 0, errors.New("demo reset disabled")
	}
	id, err := a.Service.Store.ResetDemo(ctx)
	if err != nil {
		return 0, err
	}
	a.ProfileID = id
	return id, nil
}

func (a *API) AcceptAdvisor(ctx context.Context, proposalID int64) error {
	raw, err := a.Service.Store.ResolveProposal(ctx, proposalID, "accepted")
	if err != nil {
		return err
	}
	var payload advisor.ProposalPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	for _, p := range payload.Proposals {
		switch p.Type {
		case "waive":
			st, err := a.Service.LoadProfileState(ctx, a.ProfileID)
			if err != nil {
				return err
			}
			if err := a.Service.ValidateWaive(st, learning.GraphKey(p.GraphID)); err != nil {
				return err
			}
			if err := a.Service.Store.ApplyWaiveFromProposal(ctx, a.ProfileID, p.GraphID); err != nil {
				return err
			}
		case "reorder":
			st, res, err := a.Service.PlanForProfile(ctx, a.ProfileID)
			if err != nil {
				return err
			}
			keys := KeysFromSteps(res.Path)
			newKeys, err := learning.ApplyReorderProposal(a.Service.Prereqs, keys, p.GraphID, p.AfterGraph)
			if err != nil {
				return err
			}
			_ = st
			_ = a.Service.AfterMutation(ctx, a.ProfileID, newKeys)
		}
	}
	_, res, _ := a.Service.PlanForProfile(ctx, a.ProfileID)
	_ = a.Service.AfterMutation(ctx, a.ProfileID, KeysFromSteps(res.Path))
	return nil
}

func (a *API) RejectAdvisor(ctx context.Context, proposalID int64) error {
	_, err := a.Service.Store.ResolveProposal(ctx, proposalID, "rejected")
	return err
}

func (a *API) maybeSnapshot(ctx context.Context) {
	_, res, err := a.Service.PlanForProfile(ctx, a.ProfileID)
	if err == nil {
		_ = a.Service.AfterMutation(ctx, a.ProfileID, KeysFromSteps(res.Path))
	}
}
