package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

type Service struct {
	Store    *store.Store
	Taxonomy *learning.Taxonomy
	Prereqs  *learning.PrerequisiteGraph
	Advisor  advisor.Advisor
}

func (s *Service) LoadProfileState(ctx context.Context, profileID int64) (*store.DashboardState, error) {
	return s.Store.LoadDashboard(ctx, profileID)
}

func (s *Service) PlanInputFromState(st *store.DashboardState) learning.PlanInput {
	in := learning.PlanInput{
		Taxonomy:      s.Taxonomy,
		Prereqs:       s.Prereqs,
		CustomNames:   st.CustomNames,
		ProfileSkills: st.ProfileSkills,
		Requirements:  st.Requirements,
		Additions:     st.Additions,
		Waivers:       st.Waivers,
		Completions:   st.Completions,
		PathOrderKeys: st.SnapshotKeys,
		PreviousKeys:  st.DiffBaselineKeys,
	}
	if AIPoweredGraph() && st.Profile.UseAIGraph {
		edges := st.CustomPrereqEdges
		if edges == nil {
			edges = []learning.Edge{}
		}
		if pg, err := learning.NewPrerequisiteGraph(edges); err == nil {
			in.CustomPrereqs = pg
		}
	}
	return in
}

func (s *Service) PlanState(st *store.DashboardState) (learning.PlanResult, error) {
	return learning.Plan(s.PlanInputFromState(st))
}

func (s *Service) ValidateWaive(st *store.DashboardState, key learning.SkillKey) error {
	return learning.ValidateWaive(s.PlanInputFromState(st), key)
}

func (s *Service) PlanForProfile(ctx context.Context, profileID int64) (*store.DashboardState, learning.PlanResult, error) {
	st, err := s.LoadProfileState(ctx, profileID)
	if err != nil {
		return nil, learning.PlanResult{}, err
	}
	res, err := s.PlanState(st)
	if err != nil {
		return st, res, err
	}
	return st, res, nil
}

func (s *Service) AfterMutation(ctx context.Context, profileID int64, newKeys []learning.SkillKey) error {
	return s.Store.SavePathOrder(ctx, profileID, newKeys, nil)
}

func (s *Service) SavePathOrderWithBaseline(ctx context.Context, profileID int64, newKeys, baseline []learning.SkillKey) error {
	return s.Store.SavePathOrder(ctx, profileID, newKeys, baseline)
}

func (s *Service) ProfileSummary(st *store.DashboardState) string {
	var parts []string
	for key, sk := range st.ProfileSkills {
		name := s.Taxonomy.Name(key, st.CustomNames)
		parts = append(parts, fmt.Sprintf("%s (%s, %.0fy)", name, sk.Level.Label(), sk.Years))
	}
	if len(parts) == 0 {
		return "No skills recorded"
	}
	return strings.Join(parts, "; ")
}

func (s *Service) AllowedGraphIDs(res learning.PlanResult) map[int64]struct{} {
	out := make(map[int64]struct{})
	for _, step := range res.Path {
		if step.Key.GraphID != 0 {
			out[step.Key.GraphID] = struct{}{}
		}
	}
	for _, step := range res.Gap {
		if step.Key.GraphID != 0 {
			out[step.Key.GraphID] = struct{}{}
		}
	}
	return out
}

func (s *Service) RequestAdvice(ctx context.Context, profileID int64, simulateFailure bool, simulateV1Base string) (advisor.ProposalPayload, error) {
	st, res, err := s.PlanForProfile(ctx, profileID)
	if err != nil {
		return advisor.ProposalPayload{}, err
	}
	keys := KeysFromSteps(res.Path)
	legal := s.legalReordersForPath(keys)

	if simulateFailure {
		base := strings.TrimSpace(simulateV1Base)
		if base == "" {
			return advisor.ProposalPayload{}, errors.New("advisor simulate failure is not configured")
		}
		req := advisor.Request{
			ProfileSummary: s.ProfileSummary(st),
			GoalText:       st.Profile.GoalText,
			Path:           res.Path,
			Gap:            res.Gap,
			LegalReorders:  legalReordersDTO(legal, s.graphName),
		}
		failAdvisor := advisor.NewHTTPAdvisor(advisor.HTTPConfig{
			BaseURL: base,
			Model:   "demo",
			Timeout: 3 * time.Second,
		})
		_, err := failAdvisor.Advise(ctx, req)
		return advisor.ProposalPayload{}, err
	}

	var payload advisor.ProposalPayload
	if len(legal) == 0 {
		payload = advisor.ProposalPayload{
			BridgeNotes: bridgeNoLegalMoves,
			PathKeys:    learning.PathKeyStrings(keys),
			Before:      pathStepNames(res.Path),
			After:       pathStepNames(res.Path),
		}
	} else {
		req := advisor.Request{
			ProfileSummary: s.ProfileSummary(st),
			GoalText:       st.Profile.GoalText,
			Path:           res.Path,
			Gap:            res.Gap,
			LegalReorders:  legalReordersDTO(legal, s.graphName),
		}
		raw, err := s.Advisor.Advise(ctx, req)
		if err != nil {
			return advisor.ProposalPayload{}, err
		}
		raw = advisor.SanitizePayload(raw, s.AllowedGraphIDs(res))
		payload = s.finalizeAdvicePayload(st, res, keys, legal, raw)
	}

	if !ActionableProposal(payload) {
		return payload, nil
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return advisor.ProposalPayload{}, err
	}
	if _, err := s.Store.SaveProposal(ctx, profileID, raw); err != nil {
		return advisor.ProposalPayload{}, err
	}
	return payload, nil
}

func legalReordersDTO(legal []learning.ReorderMove, name func(int64) string) []advisor.LegalReorder {
	out := make([]advisor.LegalReorder, len(legal))
	for i, m := range legal {
		afterName := ""
		if m.AfterGraphID != 0 {
			afterName = name(m.AfterGraphID)
		}
		out[i] = advisor.LegalReorder{
			MoveGraphID:  m.MoveGraphID,
			AfterGraphID: m.AfterGraphID,
			MoveName:     name(m.MoveGraphID),
			AfterName:    afterName,
		}
	}
	return out
}

func KeysFromSteps(steps []learning.PathStep) []learning.SkillKey {
	out := make([]learning.SkillKey, len(steps))
	for i, s := range steps {
		out[i] = s.Key
	}
	return out
}
