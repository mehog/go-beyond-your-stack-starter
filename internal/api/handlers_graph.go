package api

import (
	"errors"
	"net/http"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/app"
)

func (s *Server) handleGraphSuggest(w http.ResponseWriter, r *http.Request) {
	var body app.GraphSuggestInput
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	draft, err := s.App.SuggestGraph(r.Context(), body)
	if err != nil {
		writeGraphErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, draft)
}

func (s *Server) handleGraphCommit(w http.ResponseWriter, r *http.Request) {
	var body app.GraphCommitInput
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	if err := s.App.CommitGraph(r.Context(), profileID, body); err != nil {
		writeGraphErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "graph-committed"})
}

func (s *Server) handleGoalValidate(w http.ResponseWriter, r *http.Request) {
	var body app.GoalValidateInput
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.App.ValidateGoal(r.Context(), body)
	if err != nil {
		writeGraphErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func writeGraphErr(w http.ResponseWriter, err error) {
	var rejected *app.GoalRejectedError
	switch {
	case errors.As(err, &rejected):
		writeErr(w, http.StatusUnprocessableEntity, rejected.Result.Message)
	case errors.Is(err, app.ErrGoalValidationUnavailable):
		writeErr(w, http.StatusServiceUnavailable, app.ErrGoalValidationUnavailable.Error())
	case errors.Is(err, app.ErrGraphFeatureDisabled):
		writeErr(w, http.StatusForbidden, err.Error())
	case errors.Is(err, advisor.ErrGraphLLMNotConfigured):
		writeErr(w, http.StatusServiceUnavailable, "LLM is not configured for graph suggest")
	case errors.Is(err, advisor.ErrTimeout), errors.Is(err, advisor.ErrHTTP):
		writeErr(w, http.StatusServiceUnavailable, app.AdvisorErrMessage(err))
	case errors.Is(err, app.ErrGraphInvalidDraft), errors.Is(err, advisor.ErrBadResponse):
		writeErr(w, http.StatusBadGateway, app.AdvisorErrMessage(err))
	default:
		if errors.Is(err, advisor.ErrBadResponse) {
			writeErr(w, http.StatusBadGateway, app.AdvisorErrMessage(err))
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
	}
}
