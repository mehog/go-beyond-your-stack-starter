package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	ApplyGoalTemplate  bool   `json:"applyGoalTemplate"`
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
	if !AIGoalEnabled() {
		if text, ok := learning.GoalTemplateText(p.GoalType); ok {
			p.GoalText = text
		}
	}
	if err := a.Service.Store.UpdateProfile(ctx, p); err != nil {
		return err
	}
	if !in.ApplyGoalTemplate {
		return nil
	}
	reqs, ok := learning.GoalTemplateRequirements(p.GoalType)
	if !ok {
		return errors.New("invalid goal type")
	}
	before := a.pathNamesBefore(ctx)
	if err := a.Service.Store.ReplaceGoalRequirements(ctx, a.ProfileID, reqs); err != nil {
		return err
	}
	a.snapshotAfterMutation(ctx, before, "Goal requirements updated")
	return nil
}

type GapRequirementInput struct {
	GraphSkillID    int64
	CustomSkillName string
	TargetLevel     learning.Level
}

func (a *API) AddGapRequirement(ctx context.Context, in GapRequirementInput) error {
	hasGraph := in.GraphSkillID != 0
	hasCustom := strings.TrimSpace(in.CustomSkillName) != ""
	if hasGraph == hasCustom {
		return errors.New("provide graphSkillId or customSkillName")
	}
	target := in.TargetLevel
	if target < learning.LevelLearning {
		target = learning.LevelLearning
	}
	if target > learning.LevelStrong {
		target = learning.LevelStrong
	}
	before := a.pathNamesBefore(ctx)
	if hasCustom {
		name := strings.TrimSpace(in.CustomSkillName)
		if id, ok := a.Service.Taxonomy.ByName[learning.NormalizeSkillName(name)]; ok {
			hasGraph = true
			hasCustom = false
			in.GraphSkillID = id
		}
	}
	if hasGraph {
		if _, ok := a.Service.Taxonomy.ByID[in.GraphSkillID]; !ok {
			return errors.New("unknown graph skill")
		}
		if err := a.Service.Store.UpsertGraphAddition(ctx, a.ProfileID, in.GraphSkillID, target); err != nil {
			return err
		}
		a.snapshotAfterMutation(ctx, before, "Goal requirements updated")
		return nil
	}
	customID, err := a.Service.Store.EnsureCustomSkill(ctx, a.ProfileID, in.CustomSkillName)
	if err != nil {
		return err
	}
	if err := a.Service.Store.UpsertCustomAddition(ctx, a.ProfileID, customID, target); err != nil {
		return err
	}
	a.snapshotAfterMutation(ctx, before, "Goal requirements updated")
	return nil
}

func (a *API) WaiveGapSkill(ctx context.Context, key learning.SkillKey) error {
	if key.GraphID == 0 && key.CustomID == 0 {
		return errors.New("skillKey required")
	}
	st, err := a.Service.LoadProfileState(ctx, a.ProfileID)
	if err != nil {
		return err
	}
	if err := a.Service.ValidateWaive(st, key); err != nil {
		return err
	}
	before := a.pathNamesBefore(ctx)
	name := a.Service.Taxonomy.Name(key, st.CustomNames)
	if err := a.Service.Store.WaiveSkillKey(ctx, a.ProfileID, key); err != nil {
		return err
	}
	a.snapshotAfterMutation(ctx, before, "Goal requirements updated", "Skipped "+name)
	return nil
}

func (a *API) RestoreGapSkill(ctx context.Context, key learning.SkillKey) error {
	if key.GraphID == 0 && key.CustomID == 0 {
		return errors.New("skillKey required")
	}
	st, err := a.Service.LoadProfileState(ctx, a.ProfileID)
	if err != nil {
		return err
	}
	before := a.pathNamesBefore(ctx)
	name := a.Service.Taxonomy.Name(key, st.CustomNames)
	if err := a.Service.Store.UnwaiveSkillKey(ctx, a.ProfileID, key); err != nil {
		return err
	}
	a.snapshotAfterMutation(ctx, before, "Goal requirements updated", "Restored "+name)
	return nil
}

type ProfileSkillInput struct {
	GraphSkillID    int64   `json:"graphSkillId"`
	CustomSkillName string  `json:"customSkillName"`
	Level           string  `json:"level"`
	Years           float64 `json:"years"`
}

func parseProfileLevel(raw string) (learning.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "none":
		return learning.LevelNone, nil
	case "learning":
		return learning.LevelLearning, nil
	case "working":
		return learning.LevelWorking, nil
	case "strong":
		return learning.LevelStrong, nil
	default:
		return 0, fmt.Errorf("invalid level")
	}
}

func (a *API) UpsertProfileSkill(ctx context.Context, in ProfileSkillInput) error {
	level, err := parseProfileLevel(in.Level)
	if err != nil {
		return err
	}
	hasGraph := in.GraphSkillID != 0
	hasCustom := strings.TrimSpace(in.CustomSkillName) != ""
	if hasGraph == hasCustom {
		return errors.New("provide graphSkillId or customSkillName")
	}
	before := a.pathNamesBefore(ctx)
	if hasCustom {
		name := strings.TrimSpace(in.CustomSkillName)
		if id, ok := a.Service.Taxonomy.ByName[learning.NormalizeSkillName(name)]; ok {
			hasGraph = true
			hasCustom = false
			in.GraphSkillID = id
		}
	}
	if hasGraph {
		if _, ok := a.Service.Taxonomy.ByID[in.GraphSkillID]; !ok {
			return errors.New("unknown graph skill")
		}
		if err := a.Service.Store.UpsertProfileGraphSkill(ctx, a.ProfileID, in.GraphSkillID, level, in.Years); err != nil {
			return err
		}
	} else {
		customID, err := a.Service.Store.EnsureCustomSkill(ctx, a.ProfileID, in.CustomSkillName)
		if err != nil {
			return err
		}
		if err := a.Service.Store.UpsertProfileCustomSkill(ctx, a.ProfileID, customID, level, in.Years); err != nil {
			return err
		}
	}
	a.snapshotAfterMutation(ctx, before, "Profile updated")
	return nil
}

func (a *API) DeleteProfileSkill(ctx context.Context, key learning.SkillKey) error {
	if key.GraphID == 0 && key.CustomID == 0 {
		return errors.New("skillKey or graphSkillId required")
	}
	before := a.pathNamesBefore(ctx)
	if err := a.Service.Store.DeleteProfileSkillKey(ctx, a.ProfileID, key); err != nil {
		return err
	}
	a.snapshotAfterMutation(ctx, before, "Profile updated")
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
	_, res, err := a.Service.PlanForProfile(ctx, a.ProfileID)
	if err == nil {
		_ = a.Service.AfterMutation(ctx, a.ProfileID, KeysFromSteps(res.Path))
	}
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
	raw, err := a.Service.Store.PendingProposalPayload(ctx, proposalID)
	if err != nil {
		return err
	}
	var payload advisor.ProposalPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	_, resBefore, err := a.Service.PlanForProfile(ctx, a.ProfileID)
	if err != nil {
		return err
	}
	currentPathKeyStrs := learning.PathKeyStrings(KeysFromSteps(resBefore.Path))
	if len(payload.PathKeys) > 0 && !pathKeysEqual(payload.PathKeys, currentPathKeyStrs) {
		return errors.New(errPathStale)
	}
	baseline := KeysFromSteps(resBefore.Path)

	for _, p := range payload.Proposals {
		if p.Type != "waive" {
			continue
		}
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
	}

	_, res, err := a.Service.PlanForProfile(ctx, a.ProfileID)
	if err != nil {
		return err
	}
	finalKeys := KeysFromSteps(res.Path)

	for _, p := range payload.Proposals {
		if p.Type != "reorder" {
			continue
		}
		newKeys, err := learning.ApplyReorderProposal(a.Service.Prereqs, finalKeys, p.GraphID, p.AfterGraph)
		if err != nil {
			return err
		}
		finalKeys = newKeys
	}

	if err := a.Service.SavePathOrderWithBaseline(ctx, a.ProfileID, finalKeys, baseline); err != nil {
		return err
	}
	if payload.Title != "" {
		a.logAdvisorChange(ctx, payload.Title+" · advisor")
	} else {
		a.logAdvisorChange(ctx, "Learning path updated · advisor")
	}
	return a.Service.Store.MarkProposalStatus(ctx, proposalID, "accepted")
}

func (a *API) RejectAdvisor(ctx context.Context, proposalID int64) error {
	_, err := a.Service.Store.ResolveProposal(ctx, proposalID, "rejected")
	return err
}
