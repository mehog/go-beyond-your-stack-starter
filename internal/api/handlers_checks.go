package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/mehog/go-beyond-your-stack/internal/app"
)

func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusBadRequest, "invalid "+name)
		return 0, false
	}
	return id, true
}

func (s *Server) handleChecksList(w http.ResponseWriter, r *http.Request) {
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	lessonID, ok := pathID(w, r, "lessonId")
	if !ok {
		return
	}
	out, err := s.App.ListKnowledgeChecks(r.Context(), profileID, lessonID)
	if err != nil {
		writeLearnErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCheckCreate(w http.ResponseWriter, r *http.Request) {
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	lessonID, ok := pathID(w, r, "lessonId")
	if !ok {
		return
	}
	var body struct {
		Kind string `json:"kind"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	// Generation can take longer than the server-wide WriteTimeout.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(lessonWriteDeadline))
	out, err := s.App.CreateKnowledgeCheck(r.Context(), profileID, lessonID, body.Kind)
	if err != nil {
		writeLearnErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCheckGet(w http.ResponseWriter, r *http.Request) {
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	checkID, ok := pathID(w, r, "checkId")
	if !ok {
		return
	}
	out, err := s.App.GetKnowledgeCheck(r.Context(), profileID, checkID)
	if err != nil {
		writeLearnErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCheckAttempt(w http.ResponseWriter, r *http.Request) {
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	checkID, ok := pathID(w, r, "checkId")
	if !ok {
		return
	}
	var body app.CheckAttemptInput
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	out, err := s.App.RecordCheckAttempt(r.Context(), profileID, checkID, body)
	if err != nil {
		writeLearnErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
