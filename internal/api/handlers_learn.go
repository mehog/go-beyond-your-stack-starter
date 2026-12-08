package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/app"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

const lessonWriteDeadline = 2 * time.Minute

func (s *Server) handleLearnGet(w http.ResponseWriter, r *http.Request) {
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	out, err := s.App.GetLearn(r.Context(), profileID, r.PathValue("skillKey"))
	if err != nil {
		writeLearnErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleLessonsGenerate(w http.ResponseWriter, r *http.Request) {
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	// Generation can take longer than the server-wide WriteTimeout.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(lessonWriteDeadline))
	replace := r.URL.Query().Get("replace") == "1"
	out, err := s.App.GenerateLessons(r.Context(), profileID, r.PathValue("skillKey"), replace)
	if err != nil {
		writeLearnErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func writeLearnErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, app.ErrGraphFeatureDisabled):
		writeErr(w, http.StatusForbidden, "Lessons are available for AI skill graph profiles only")
	case errors.Is(err, app.ErrStepNotOnPath), errors.Is(err, store.ErrNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrLessonsInProgress), errors.Is(err, store.ErrLessonsExist):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, app.ErrInvalidCheckKind), errors.Is(err, app.ErrInvalidScore):
		writeErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, app.ErrCheckHTMLRejected):
		writeErr(w, http.StatusBadGateway, "The generated check did not pass our safety checks. Please try again.")
	case errors.Is(err, app.ErrLessonsUnavailable), errors.Is(err, app.ErrChecksUnavailable), errors.Is(err, advisor.ErrGraphLLMNotConfigured):
		writeErr(w, http.StatusServiceUnavailable, "Lesson generation is not configured on the server")
	case errors.Is(err, advisor.ErrTimeout):
		writeErr(w, http.StatusServiceUnavailable, "The AI took too long to respond. Please try again.")
	case errors.Is(err, advisor.ErrHTTP):
		writeErr(w, http.StatusServiceUnavailable, "The AI service is unavailable. Please try again.")
	case errors.Is(err, app.ErrLessonsInvalid), errors.Is(err, advisor.ErrBadResponse):
		writeErr(w, http.StatusBadGateway, "The AI response was not usable. Please try again.")
	default:
		writeErr(w, http.StatusInternalServerError, err.Error())
	}
}
