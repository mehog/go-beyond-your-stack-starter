package web

import (
	"net/http"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func (s *Server) pageFromRequest(r *http.Request) PageData {
	extra := PageData{
		Status: r.URL.Query().Get("status"),
		Error:  r.URL.Query().Get("error"),
	}
	if extra.Error != "" {
		if decoded, err := urlDecode(extra.Error); err == nil {
			extra.Error = decoded
		}
	}
	return s.buildPage(r, extra)
}

func (s *Server) buildPage(r *http.Request, extra PageData) PageData {
	st, res, err := s.Service.PlanForProfile(r.Context(), s.ProfileID)
	if err != nil {
		return PageData{CSRF: s.CSRF.TokenForRequest(r), Error: err.Error()}
	}
	var skills []SkillRow
	for key, sk := range st.ProfileSkills {
		skills = append(skills, SkillRow{
			Name:  s.Service.Taxonomy.Name(key, st.CustomNames),
			Level: sk.Level.Label(),
			Years: sk.Years,
		})
	}
	var next *learning.PathStep
	if res.NextKey != nil {
		for i := range res.Path {
			if res.Path[i].Key == *res.NextKey {
				next = &res.Path[i]
				break
			}
		}
	}
	days := 0
	if st.Profile.DailyBudgetMinutes > 0 {
		days = (res.RemainingMins + st.Profile.DailyBudgetMinutes - 1) / st.Profile.DailyBudgetMinutes
	}
	var prop *advisor.ProposalPayload
	var propID int64
	if st.PendingProposal != nil {
		propID = st.PendingProposal.ID
		var p advisor.ProposalPayload
		if err := jsonDecode(st.PendingProposal.Payload, &p); err == nil {
			prop = &p
		}
	}
	picks := []GraphOption{
		{ID: 521, Name: "Playwright"},
		{ID: 88, Name: "Kubernetes"},
		{ID: 70, Name: "GraphQL"},
	}
	status := humanStatus(extra.Status)
	return PageData{
		CSRF:            s.CSRF.TokenForRequest(r),
		Profile:         st.Profile,
		ProfileSkills:   skills,
		Gap:             res.Gap,
		Path:            res.Path,
		NextStep:        next,
		Diff:            res.Diff,
		TotalMinutes:    res.TotalMinutes,
		RemainingMins:   res.RemainingMins,
		DaysEstimate:    days,
		Status:          status,
		Error:           extra.Error,
		PendingProposal: prop,
		ProposalID:      propID,
		GraphPickList:   picks,
	}
}

func humanStatus(code string) string {
	switch code {
	case "profile-saved":
		return "Profile saved."
	case "gap-updated":
		return "Gap updated: requirement added."
	case "gap-waived":
		return "Gap updated: requirement waived."
	case "step-complete":
		return "Step marked complete."
	case "advisor-ready":
		return "Advisor proposal ready for review."
	case "advisor-accepted":
		return "Advisor proposal accepted; path recalculated."
	case "advisor-rejected":
		return "Advisor proposal rejected."
	default:
		return code
	}
}
