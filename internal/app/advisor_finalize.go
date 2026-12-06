package app

import (
	"errors"
	"log"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

const bridgeNoLegalMoves = "Your current order already respects the prerequisites."
const errPathStale = "Your learning path changed. Request fresh advice."

// ActionableProposal is true when the user can accept at least one proposed change.
func ActionableProposal(payload advisor.ProposalPayload) bool {
	return len(payload.Proposals) > 0
}

func (s *Service) legalReordersForPath(keys []learning.SkillKey) []learning.ReorderMove {
	return learning.LegalReorderMoves(s.Prereqs, keys)
}

func pathStepNames(steps []learning.PathStep) []string {
	out := make([]string, len(steps))
	for i, s := range steps {
		out[i] = s.Name
	}
	return out
}

func (s *Service) graphName(id int64) string {
	if sk, ok := s.Taxonomy.ByID[id]; ok {
		return sk.Name
	}
	return ""
}

func (s *Service) proposalMoveKey(p advisor.Proposal) string {
	return learning.ReorderMove{MoveGraphID: p.GraphID, AfterGraphID: p.AfterGraph}.Key()
}

func legalMoveSet(legal []learning.ReorderMove) map[string]struct{} {
	out := make(map[string]struct{}, len(legal))
	for _, m := range legal {
		out[m.Key()] = struct{}{}
	}
	return out
}

func (s *Service) finalizeAdvicePayload(
	st *store.DashboardState,
	res learning.PlanResult,
	keys []learning.SkillKey,
	legal []learning.ReorderMove,
	raw advisor.ProposalPayload,
) advisor.ProposalPayload {
	pathKeyStrs := learning.PathKeyStrings(keys)
	before := pathStepNames(res.Path)

	base := advisor.ProposalPayload{
		BridgeNotes: raw.BridgeNotes,
		PathKeys:    pathKeyStrs,
		Before:      before,
	}

	allowed := legalMoveSet(legal)
	var reorder *advisor.Proposal
	for _, p := range raw.Proposals {
		if p.Type != "reorder" {
			continue
		}
		if _, ok := allowed[s.proposalMoveKey(p)]; !ok {
			continue
		}
		cp := p
		reorder = &cp
		break
	}

	if reorder == nil {
		var waive *advisor.Proposal
		for _, p := range raw.Proposals {
			if p.Type != "waive" {
				continue
			}
			if err := s.ValidateWaive(st, learning.GraphKey(p.GraphID)); err != nil {
				continue
			}
			cp := p
			waive = &cp
			break
		}
		if waive != nil {
			base.Proposals = []advisor.Proposal{*waive}
			base.Title = "Skip " + s.graphName(waive.GraphID)
			base.After = append([]string(nil), before...)
			return base
		}
		base.BridgeNotes = bridgeNoLegalMoves
		base.After = append([]string(nil), before...)
		return base
	}

	newKeys, err := learning.ApplyReorderProposal(s.Prereqs, keys, reorder.GraphID, reorder.AfterGraph)
	if err != nil {
		base.BridgeNotes = bridgeNoLegalMoves
		base.After = append([]string(nil), before...)
		return base
	}
	_, sim, err := s.planWithPathKeys(st, newKeys)
	if err != nil {
		base.BridgeNotes = bridgeNoLegalMoves
		base.After = append([]string(nil), before...)
		return base
	}

	base.Proposals = []advisor.Proposal{*reorder}
	base.Title = learning.ReorderTitle(s.graphName, reorder.GraphID, reorder.AfterGraph)
	base.After = pathStepNames(sim.Path)
	return base
}

func (s *Service) planWithPathKeys(st *store.DashboardState, newKeys []learning.SkillKey) (*store.DashboardState, learning.PlanResult, error) {
	clone := *st
	clone.SnapshotKeys = append([]learning.SkillKey(nil), newKeys...)
	res, err := s.PlanState(&clone)
	return &clone, res, err
}

func pathKeysEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// UserFacingPlanError maps learning errors to API-safe messages; logs numeric prerequisite forms.
func (s *Service) UserFacingPlanError(err error) string {
	var ov *learning.OrderViolationError
	if errors.As(err, &ov) {
		log.Printf("plan order violation: %v", err)
		before := s.graphName(ov.Before)
		after := s.graphName(ov.After)
		if before == "" {
			before = "a required skill"
		}
		if after == "" {
			after = "a dependent skill"
		}
		return before + " must come before " + after
	}
	return err.Error()
}
