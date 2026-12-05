package app

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

type ProfileDTO struct {
	ID                 int64  `json:"id"`
	DisplayName        string `json:"displayName"`
	GoalType           string `json:"goalType"`
	GoalText           string `json:"goalText"`
	DailyBudgetMinutes int    `json:"dailyBudgetMinutes"`
}

type SkillRowDTO struct {
	SkillKey     string  `json:"skillKey,omitempty"`
	GraphSkillID int64   `json:"graphSkillId,omitempty"`
	Name         string  `json:"name"`
	Level        string  `json:"level"`
	Years        float64 `json:"years"`
}

type PathStepDTO struct {
	SkillKey          string   `json:"skillKey"`
	GraphSkillID      int64    `json:"graphSkillId,omitempty"`
	Name              string   `json:"name"`
	TargetLevel       string   `json:"targetLevel"`
	CurrentLevel      string   `json:"currentLevel"`
	Minutes           int      `json:"minutes"`
	Completed         bool     `json:"completed"`
	Prerequisites     []string `json:"prerequisites,omitempty"`
	CanSkip           *bool    `json:"canSkip,omitempty"`
	SkipBlockedReason string   `json:"skipBlockedReason,omitempty"`
}

type PathDiffDTO struct {
	Added            []string `json:"added"`
	Dropped          []string `json:"dropped"`
	Moved            []string `json:"moved"`
	RetainedComplete []string `json:"retainedComplete"`
}

type DashboardDTO struct {
	Profile             ProfileDTO               `json:"profile"`
	ProfileSkills       []SkillRowDTO            `json:"profileSkills"`
	Gap                 []PathStepDTO            `json:"gap"`
	Path                []PathStepDTO            `json:"path"`
	NextStep            *PathStepDTO             `json:"nextStep"`
	Diff                PathDiffDTO              `json:"diff"`
	TotalMinutes        int                      `json:"totalMinutes"`
	RemainingMinutes    int                      `json:"remainingMinutes"`
	DaysEstimate        int                      `json:"daysEstimate"`
	PathProgressPercent int                      `json:"pathProgressPercent"`
	PlanError           string                   `json:"planError,omitempty"`
	PendingProposal     *advisor.ProposalPayload `json:"pendingProposal,omitempty"`
	ProposalID          int64                    `json:"proposalId,omitempty"`
	DemoResetEnabled    bool                     `json:"demoResetEnabled"`
}

func (a *API) LoadDashboard(ctx context.Context, profileID int64) (DashboardDTO, error) {
	st, err := a.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		return DashboardDTO{}, err
	}
	out := DashboardDTO{
		Profile:          profileFromStore(st.Profile),
		DemoResetEnabled: a.DemoResetEnabled,
	}
	keys := make([]learning.SkillKey, 0, len(st.ProfileSkills))
	for key := range st.ProfileSkills {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		ni := a.Service.Taxonomy.Name(keys[i], st.CustomNames)
		nj := a.Service.Taxonomy.Name(keys[j], st.CustomNames)
		if ni == nj {
			return keys[i].String() < keys[j].String()
		}
		return ni < nj
	})
	for _, key := range keys {
		sk := st.ProfileSkills[key]
		row := SkillRowDTO{
			SkillKey: key.String(),
			Name:     a.Service.Taxonomy.Name(key, st.CustomNames),
			Level:    sk.Level.Label(),
			Years:    sk.Years,
		}
		if key.GraphID != 0 {
			row.GraphSkillID = key.GraphID
		}
		out.ProfileSkills = append(out.ProfileSkills, row)
	}
	if st.PendingProposal != nil {
		out.ProposalID = st.PendingProposal.ID
		var p advisor.ProposalPayload
		if err := json.Unmarshal(st.PendingProposal.Payload, &p); err == nil {
			out.PendingProposal = &p
		}
	}
	res, planErr := a.Service.PlanState(st)
	if planErr != nil {
		out.PlanError = planErr.Error()
		return out, nil
	}
	out.Gap = pathStepsDTO(res.Gap)
	a.enrichGapSkip(st, out.Gap)
	out.Path = pathStepsDTO(res.Path)
	out.Diff = diffDTO(res.Diff)
	out.TotalMinutes = res.TotalMinutes
	out.RemainingMinutes = res.RemainingMins
	out.PathProgressPercent = pathProgressPct(res.Path)
	if res.NextKey != nil {
		for i := range res.Path {
			if res.Path[i].Key == *res.NextKey {
				step := stepDTO(res.Path[i])
				out.NextStep = &step
				break
			}
		}
	}
	if st.Profile.DailyBudgetMinutes > 0 {
		out.DaysEstimate = (res.RemainingMins + st.Profile.DailyBudgetMinutes - 1) / st.Profile.DailyBudgetMinutes
	}
	return out, nil
}

func profileFromStore(p store.Profile) ProfileDTO {
	return ProfileDTO{
		ID:                 p.ID,
		DisplayName:        p.DisplayName,
		GoalType:           p.GoalType,
		GoalText:           p.GoalText,
		DailyBudgetMinutes: p.DailyBudgetMinutes,
	}
}

func pathStepsDTO(steps []learning.PathStep) []PathStepDTO {
	out := make([]PathStepDTO, len(steps))
	for i, s := range steps {
		out[i] = stepDTO(s)
	}
	return out
}

func stepDTO(s learning.PathStep) PathStepDTO {
	return PathStepDTO{
		SkillKey:      s.Key.String(),
		GraphSkillID:  s.Key.GraphID,
		Name:          s.Name,
		TargetLevel:   s.TargetLevel.Label(),
		CurrentLevel:  s.CurrentLevel.Label(),
		Minutes:       s.Minutes,
		Completed:     s.Completed,
		Prerequisites: s.Prerequisites,
	}
}

func diffDTO(d learning.PathDiff) PathDiffDTO {
	return PathDiffDTO{
		Added:            d.Added,
		Dropped:          d.Dropped,
		Moved:            d.Moved,
		RetainedComplete: d.RetainedComplete,
	}
}

func (a *API) enrichGapSkip(st *store.DashboardState, gap []PathStepDTO) {
	in := a.Service.PlanInputFromState(st)
	graphReq := learning.GraphRequiredIDs(in)
	for i := range gap {
		key, err := learning.ParseSkillKey(gap[i].SkillKey)
		if err != nil {
			continue
		}
		if err := a.Service.ValidateWaive(st, key); err != nil {
			no := false
			gap[i].CanSkip = &no
			if key.GraphID != 0 {
				deps := a.Service.Prereqs.HardDependents(graphReq, key.GraphID)
				if len(deps) > 0 {
					names := make([]string, len(deps))
					for j, id := range deps {
						names[j] = a.Service.Taxonomy.Name(learning.GraphKey(id), st.CustomNames)
					}
					gap[i].SkipBlockedReason = "Required by " + strings.Join(names, ", ")
					continue
				}
			}
			gap[i].SkipBlockedReason = strings.TrimPrefix(err.Error(), "cannot waive ")
		} else {
			yes := true
			gap[i].CanSkip = &yes
		}
	}
}

func pathProgressPct(path []learning.PathStep) int {
	if len(path) == 0 {
		return 0
	}
	done := 0
	for _, step := range path {
		if step.Completed {
			done++
		}
	}
	return done * 100 / len(path)
}
