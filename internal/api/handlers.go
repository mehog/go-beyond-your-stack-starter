package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/app"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func resolveSkillKey(skillKey string, graphID int64) (learning.SkillKey, error) {
	if strings.TrimSpace(skillKey) != "" {
		return learning.ParseSkillKey(skillKey)
	}
	if graphID != 0 {
		return learning.GraphKey(graphID), nil
	}
	return learning.SkillKey{}, errors.New("skillKey or graphSkillId required")
}

func (s *Server) handleExportMarkdown(w http.ResponseWriter, r *http.Request) {
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	md, err := s.App.ExportMarkdown(r.Context(), profileID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(md))
}

func (s *Server) handleProfileUpdate(w http.ResponseWriter, r *http.Request) {
	var body app.ProfileUpdate
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.UpdateProfile(r.Context(), profileID, body); err != nil {
		var rejected *app.GoalRejectedError
		if errors.As(err, &rejected) || errors.Is(err, app.ErrGoalValidationUnavailable) {
			writeGraphErr(w, err)
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "profile-saved"})
}

func (s *Server) handleProfileSkillUpsert(w http.ResponseWriter, r *http.Request) {
	var body app.ProfileSkillInput
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.UpsertProfileSkill(r.Context(), profileID, body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "profile-skill-saved"})
}

type profileSkillDeleteBody struct {
	GraphSkillID int64  `json:"graphSkillId"`
	SkillKey     string `json:"skillKey"`
}

func (s *Server) handleProfileSkillDelete(w http.ResponseWriter, r *http.Request) {
	var body profileSkillDeleteBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	key, err := resolveSkillKey(body.SkillKey, body.GraphSkillID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.DeleteProfileSkill(r.Context(), profileID, key); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "profile-skill-removed"})
}

type gapRequirementBody struct {
	GraphSkillID    int64  `json:"graphSkillId"`
	CustomSkillName string `json:"customSkillName"`
	TargetLevel     string `json:"targetLevel"`
}

func (s *Server) handleGapAdd(w http.ResponseWriter, r *http.Request) {
	var body gapRequirementBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.AddGapRequirement(r.Context(), profileID, app.GapRequirementInput{
		GraphSkillID:    body.GraphSkillID,
		CustomSkillName: body.CustomSkillName,
		TargetLevel:     app.ParseGapTargetLevel(body.TargetLevel),
	}); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "gap-updated"})
}

type gapWaiveBody struct {
	GraphSkillID int64  `json:"graphSkillId"`
	SkillKey     string `json:"skillKey"`
}

func (s *Server) handleGapWaive(w http.ResponseWriter, r *http.Request) {
	var body gapWaiveBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	key, err := resolveSkillKey(body.SkillKey, body.GraphSkillID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.WaiveGapSkill(r.Context(), profileID, key); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "gap-waived"})
}

func (s *Server) handleGapRestore(w http.ResponseWriter, r *http.Request) {
	var body gapWaiveBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	key, err := resolveSkillKey(body.SkillKey, body.GraphSkillID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.RestoreGapSkill(r.Context(), profileID, key); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "gap-restored"})
}

type completeBody struct {
	SkillKey string `json:"skillKey"`
}

func (s *Server) handleComplete(w http.ResponseWriter, r *http.Request) {
	var body completeBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.CompletePathStep(r.Context(), profileID, body.SkillKey); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "step-complete"})
}

type advisorRequestBody struct {
	SimulateFailure bool `json:"simulateFailure"`
}

func (s *Server) handleAdvisorRequest(w http.ResponseWriter, r *http.Request) {
	var body advisorRequestBody
	if err := decodeOptionalJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	payload, err := s.App.Service.RequestAdvice(
		r.Context(),
		profileID,
		body.SimulateFailure,
		s.App.AdvisorSimulateV1Base,
	)
	if err != nil {
		writeErr(w, http.StatusServiceUnavailable, app.AdvisorErrMessage(err))
		return
	}
	out := map[string]any{"status": "advisor-ready"}
	if !app.ActionableProposal(payload) {
		out["info"] = payload
	}
	writeJSON(w, http.StatusOK, out)
}

type proposalBody struct {
	ProposalID int64 `json:"proposalId"`
}

func (s *Server) handleAdvisorAccept(w http.ResponseWriter, r *http.Request) {
	var body proposalBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.AcceptAdvisor(r.Context(), profileID, body.ProposalID); err != nil {
		writeErr(w, http.StatusBadRequest, s.App.Service.UserFacingPlanError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "advisor-accepted"})
}

func (s *Server) handleAdvisorReject(w http.ResponseWriter, r *http.Request) {
	var body proposalBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.RejectAdvisor(r.Context(), profileID, body.ProposalID); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "advisor-rejected"})
}

func (s *Server) handleDemoReset(w http.ResponseWriter, r *http.Request) {
	if !s.App.DemoResetEnabled {
		http.NotFound(w, r)
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	isDemo, err := s.App.Service.Store.ProfileIsDemo(r.Context(), profileID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !isDemo {
		writeErr(w, http.StatusForbidden, "demo reset requires a demo profile")
		return
	}
	id, err := s.App.ResetDemo(r.Context())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "demo-reset", "profileId": id})
}
