package api

import (
	"net/http"

	"github.com/mehog/go-beyond-your-stack/internal/app"
)

type Server struct {
	App  *app.API
	CSRF *CSRF
}

func (s *Server) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET /", s.handleRoot)
	mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/session", s.handleSession)
	mux.HandleFunc("GET /api/v1/meta", s.handleMeta)
	mux.HandleFunc("GET /api/v1/dashboard", s.handleDashboard)
	mux.HandleFunc("GET /api/v1/export/markdown", s.handleExportMarkdown)
	mux.HandleFunc("PUT /api/v1/profile", s.handleProfileUpdate)
	mux.HandleFunc("PUT /api/v1/profile/skills", s.handleProfileSkillUpsert)
	mux.HandleFunc("DELETE /api/v1/profile/skills", s.handleProfileSkillDelete)
	mux.HandleFunc("POST /api/v1/gap/requirements", s.handleGapAdd)
	mux.HandleFunc("POST /api/v1/gap/waivers", s.handleGapWaive)
	mux.HandleFunc("DELETE /api/v1/gap/waivers", s.handleGapRestore)
	mux.HandleFunc("POST /api/v1/path/complete", s.handleComplete)
	mux.HandleFunc("POST /api/v1/advisor/request", s.handleAdvisorRequest)
	mux.HandleFunc("POST /api/v1/advisor/accept", s.handleAdvisorAccept)
	mux.HandleFunc("POST /api/v1/advisor/reject", s.handleAdvisorReject)
	mux.HandleFunc("POST /api/v1/demo/reset", s.handleDemoReset)
	mux.HandleFunc("POST /api/v1/auth/register", s.handleAuthRegister)
	mux.HandleFunc("POST /api/v1/auth/login", s.handleAuthLogin)
	mux.HandleFunc("POST /api/v1/auth/demo", s.handleAuthDemo)
	mux.HandleFunc("POST /api/v1/goal/validate", s.handleGoalValidate)
	mux.HandleFunc("GET /api/v1/learn/{skillKey}", s.handleLearnGet)
	mux.HandleFunc("POST /api/v1/learn/{skillKey}/lessons/generate", s.handleLessonsGenerate)
	mux.HandleFunc("GET /api/v1/lessons/{lessonId}/checks", s.handleChecksList)
	mux.HandleFunc("POST /api/v1/lessons/{lessonId}/checks", s.handleCheckCreate)
	mux.HandleFunc("GET /api/v1/checks/{checkId}", s.handleCheckGet)
	mux.HandleFunc("POST /api/v1/checks/{checkId}/attempts", s.handleCheckAttempt)
	mux.HandleFunc("POST /api/v1/graph/suggest", s.handleGraphSuggest)
	mux.HandleFunc("POST /api/v1/graph/commit", s.handleGraphCommit)
	mux.HandleFunc("GET /demo/advisor-fail", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusServiceUnavailable, "demo failure")
	})
	mux.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusServiceUnavailable, "demo LLM failure")
	})
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"api": "/api/v1",
		"ui":  "http://localhost:4200",
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"csrfToken": s.CSRF.TokenForRequest(r),
	})
}

func (s *Server) handleMeta(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.App.Meta())
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	profileID, ok := s.requireProfileID(w, r)
	if !ok {
		return
	}
	d, err := s.App.LoadDashboard(r.Context(), profileID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, d)
}
