package web

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

type Server struct {
	Service   *Service
	CSRF      *CSRF
	Templates *template.Template
	ProfileID int64
}

type PageData struct {
	CSRF            string
	Profile         store.Profile
	ProfileSkills   []SkillRow
	Gap             []learning.PathStep
	Path            []learning.PathStep
	NextStep        *learning.PathStep
	Diff            learning.PathDiff
	TotalMinutes    int
	RemainingMins   int
	DaysEstimate    int
	Status          string
	Error           string
	PendingProposal *advisor.ProposalPayload
	ProposalID      int64
	GraphPickList   []GraphOption
}

type SkillRow struct {
	Name  string
	Level string
	Years float64
}

type GraphOption struct {
	ID   int64
	Name string
}

func (s *Server) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET /", s.handleDashboard)
	mux.HandleFunc("GET /export.md", s.handleExportMarkdown)
	mux.HandleFunc("GET /static/", s.handleStatic)
	mux.HandleFunc("GET /demo/advisor-fail", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"demo failure"}`))
	})
	mux.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"demo LLM failure"}`))
	})
	mux.HandleFunc("POST /profile/save", s.handleProfileSave)
	mux.HandleFunc("POST /gap/add", s.handleGapAdd)
	mux.HandleFunc("POST /gap/waive", s.handleGapWaive)
	mux.HandleFunc("POST /path/complete", s.handleComplete)
	mux.HandleFunc("POST /advisor/request", s.handleAdvisorRequest)
	mux.HandleFunc("POST /advisor/accept", s.handleAdvisorAccept)
	mux.HandleFunc("POST /advisor/reject", s.handleAdvisorReject)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	data, err := Assets.ReadFile(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if strings.HasSuffix(path, ".css") {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	}
	_, _ = w.Write(data)
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	data := s.pageFromRequest(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.Templates.ExecuteTemplate(w, "dashboard.html", data); err != nil {
		log.Printf("template: %v", err)
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, extra PageData) {
	data := s.buildPage(r, extra)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.Templates.ExecuteTemplate(w, "dashboard.html", data); err != nil {
		log.Printf("template: %v", err)
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

func (s *Server) handleProfileSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	budget, _ := strconv.Atoi(r.FormValue("daily_budget_minutes"))
	if budget <= 0 {
		budget = 20
	}
	p := store.Profile{
		ID:                 s.ProfileID,
		DisplayName:        strings.TrimSpace(r.FormValue("display_name")),
		GoalType:           r.FormValue("goal_type"),
		GoalText:           strings.TrimSpace(r.FormValue("goal_text")),
		DailyBudgetMinutes: budget,
	}
	if p.DisplayName == "" || p.GoalText == "" {
		s.render(w, r, PageData{Error: "name and goal are required"})
		return
	}
	if err := s.Service.Store.UpdateProfile(r.Context(), p); err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	http.Redirect(w, r, "/?status=profile-saved", http.StatusSeeOther)
}

func (s *Server) handleGapAdd(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	id, _ := strconv.ParseInt(r.FormValue("graph_skill_id"), 10, 64)
	if id == 0 {
		s.render(w, r, PageData{Error: "pick a skill to add"})
		return
	}
	if err := s.Service.Store.AddGraphRequirement(r.Context(), s.ProfileID, id, learning.LevelLearning); err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	st, res, err := s.Service.PlanForProfile(r.Context(), s.ProfileID)
	if err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	_ = st
	_ = s.Service.AfterMutation(r.Context(), s.ProfileID, keysFromSteps(res.Path))
	http.Redirect(w, r, "/?status=gap-updated", http.StatusSeeOther)
}

func (s *Server) handleGapWaive(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("graph_skill_id"), 10, 64)
	if err := s.Service.Store.WaiveGraphSkill(r.Context(), s.ProfileID, id); err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	st, res, err := s.Service.PlanForProfile(r.Context(), s.ProfileID)
	if err != nil {
		s.render(w, r, PageData{Error: mapPlanErr(err)})
		return
	}
	_ = st
	_ = s.Service.AfterMutation(r.Context(), s.ProfileID, keysFromSteps(res.Path))
	http.Redirect(w, r, "/?status=gap-waived", http.StatusSeeOther)
}

func (s *Server) handleComplete(w http.ResponseWriter, r *http.Request) {
	key, err := parseSkillKey(r.FormValue("skill_key"))
	if err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	if err := s.Service.Store.CompleteStep(r.Context(), s.ProfileID, key); err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	_, res, err := s.Service.PlanForProfile(r.Context(), s.ProfileID)
	if err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	_ = s.Service.AfterMutation(r.Context(), s.ProfileID, keysFromSteps(res.Path))
	http.Redirect(w, r, "/?status=step-complete", http.StatusSeeOther)
}

func (s *Server) handleAdvisorRequest(w http.ResponseWriter, r *http.Request) {
	_, err := s.Service.RequestAdvice(r.Context(), s.ProfileID)
	if err != nil {
		msg := advisorErrMessage(err)
		http.Redirect(w, r, "/?error="+urlQuery(msg), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/?status=advisor-ready", http.StatusSeeOther)
}

func (s *Server) handleAdvisorAccept(w http.ResponseWriter, r *http.Request) {
	propID, _ := strconv.ParseInt(r.FormValue("proposal_id"), 10, 64)
	raw, err := s.Service.Store.ResolveProposal(r.Context(), propID, "accepted")
	if err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	var payload advisor.ProposalPayload
	if err := jsonUnmarshal(raw, &payload); err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	for _, p := range payload.Proposals {
		switch p.Type {
		case "waive":
			if err := s.Service.Store.ApplyWaiveFromProposal(r.Context(), s.ProfileID, p.GraphID); err != nil {
				s.render(w, r, PageData{Error: err.Error()})
				return
			}
		case "reorder":
			st, res, err := s.Service.PlanForProfile(r.Context(), s.ProfileID)
			if err != nil {
				s.render(w, r, PageData{Error: err.Error()})
				return
			}
			keys := keysFromSteps(res.Path)
			newKeys, err := learning.ApplyReorderProposal(s.Service.Prereqs, keys, p.GraphID, p.AfterGraph)
			if err != nil {
				s.render(w, r, PageData{Error: err.Error()})
				return
			}
			_ = st
			_ = s.Service.AfterMutation(r.Context(), s.ProfileID, newKeys)
		}
	}
	_, res, _ := s.Service.PlanForProfile(r.Context(), s.ProfileID)
	_ = s.Service.AfterMutation(r.Context(), s.ProfileID, keysFromSteps(res.Path))
	http.Redirect(w, r, "/?status=advisor-accepted", http.StatusSeeOther)
}

func (s *Server) handleAdvisorReject(w http.ResponseWriter, r *http.Request) {
	propID, _ := strconv.ParseInt(r.FormValue("proposal_id"), 10, 64)
	_, err := s.Service.Store.ResolveProposal(r.Context(), propID, "rejected")
	if err != nil {
		s.render(w, r, PageData{Error: err.Error()})
		return
	}
	http.Redirect(w, r, "/?status=advisor-rejected", http.StatusSeeOther)
}

func keysFromSteps(steps []learning.PathStep) []learning.SkillKey {
	out := make([]learning.SkillKey, len(steps))
	for i, s := range steps {
		out[i] = s.Key
	}
	return out
}

func parseSkillKey(raw string) (learning.SkillKey, error) {
	parts := strings.SplitN(raw, ":", 2)
	if len(parts) != 2 {
		return learning.SkillKey{}, fmt.Errorf("invalid skill key")
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return learning.SkillKey{}, err
	}
	if parts[0] == "g" {
		return learning.GraphKey(id), nil
	}
	if parts[0] == "c" {
		return learning.CustomKey(id), nil
	}
	return learning.SkillKey{}, fmt.Errorf("invalid skill key prefix")
}

func mapPlanErr(err error) string {
	return err.Error()
}

func advisorErrMessage(err error) string {
	switch {
	case errors.Is(err, advisor.ErrHTTP):
		return "Advisor unavailable (upstream error). Your learning path is unchanged."
	case errors.Is(err, advisor.ErrTimeout):
		return "Advisor timed out. Your learning path is unchanged."
	case errors.Is(err, advisor.ErrBadResponse):
		return "Advisor returned invalid data. Your learning path is unchanged."
	default:
		return "Advisor request failed. Your learning path is unchanged."
	}
}

// small helpers to avoid importing encoding/json in every handler path twice
func jsonUnmarshal(b []byte, v any) error {
	return jsonDecode(b, v)
}
