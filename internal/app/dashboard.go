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
	IsDemo             bool   `json:"isDemo"`
	UseAIGraph         bool   `json:"useAiGraph"`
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
	Task              string   `json:"task,omitempty"`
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
	AtTarget            []PathStepDTO            `json:"atTarget"`
	WaivedSkills        []PathStepDTO            `json:"waivedSkills"`
	Path                []PathStepDTO            `json:"path"`
	NextStep            *PathStepDTO             `json:"nextStep"`
	Diff                PathDiffDTO              `json:"diff"`
	PlanHistory         []string                 `json:"planHistory"`
	TotalMinutes        int                      `json:"totalMinutes"`
	RemainingMinutes    int                      `json:"remainingMinutes"`
	DaysEstimate        int                      `json:"daysEstimate"`
	PathProgressPercent int                      `json:"pathProgressPercent"`
	PlanError           string                   `json:"planError,omitempty"`
	PendingProposal     *advisor.ProposalPayload `json:"pendingProposal,omitempty"`
	ProposalID          int64                    `json:"proposalId,omitempty"`
}

func (a *API) LoadDashboard(ctx context.Context, profileID int64) (DashboardDTO, error) {
	st, err := a.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		return DashboardDTO{}, err
	}
	out := DashboardDTO{
		Profile:       profileFromStore(st.Profile),
		ProfileSkills: make([]SkillRowDTO, 0),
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
	out.AtTarget, out.WaivedSkills = a.requirementViews(st)
	history, err := a.Service.Store.LoadPlanEvents(ctx, profileID, 50)
	if err == nil {
		out.PlanHistory = history
	}
	return out, nil
}

func (a *API) requirementViews(st *store.DashboardState) (atTarget, waived []PathStepDTO) {
	targets := learning.EffectiveTargets(st.Requirements, st.Additions)
	in := a.Service.PlanInputFromState(st)
	type named struct {
		name string
		dto  PathStepDTO
	}
	var met []named
	var skip []named
	for key, target := range targets {
		step, err := learning.BuildStep(in, key, target)
		if err != nil {
			continue
		}
		d := stepDTO(step)
		if _, ok := st.Waivers[key]; ok {
			skip = append(skip, named{name: step.Name, dto: d})
			continue
		}
		if step.CurrentLevel >= target {
			met = append(met, named{name: step.Name, dto: d})
		}
	}
	sort.Slice(met, func(i, j int) bool { return met[i].name < met[j].name })
	sort.Slice(skip, func(i, j int) bool { return skip[i].name < skip[j].name })
	atTarget = make([]PathStepDTO, len(met))
	waived = make([]PathStepDTO, len(skip))
	for i, n := range met {
		atTarget[i] = n.dto
	}
	for i, n := range skip {
		waived[i] = n.dto
	}
	return atTarget, waived
}

func profileFromStore(p store.Profile) ProfileDTO {
	return ProfileDTO{
		ID:                 p.ID,
		DisplayName:        p.DisplayName,
		GoalType:           p.GoalType,
		GoalText:           p.GoalText,
		DailyBudgetMinutes: p.DailyBudgetMinutes,
		IsDemo:             p.IsDemo,
		UseAIGraph:         p.UseAIGraph,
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
		Task:          s.Task,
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
