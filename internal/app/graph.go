package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

var ErrGraphFeatureDisabled = errors.New("AI skill graph is disabled")
var ErrGraphInvalidDraft = errors.New("invalid graph draft")

type GraphSuggestInput struct {
	GoalType string `json:"goalType"`
	GoalText string `json:"goalText"`
}

type GraphSkillDTO struct {
	Name        string `json:"name"`
	TargetLevel string `json:"targetLevel"`
}

type GraphEdgeDTO struct {
	Before string `json:"before"`
	After  string `json:"after"`
}

type GraphDraftDTO struct {
	Skills        []GraphSkillDTO `json:"skills"`
	Prerequisites []GraphEdgeDTO  `json:"prerequisites"`
	Suggestions   []string        `json:"suggestions"`
}

type GraphClaimDTO struct {
	Name  string  `json:"name"`
	Level string  `json:"level"`
	Years float64 `json:"years"`
}

type GraphCommitInput struct {
	Skills        []GraphSkillDTO `json:"skills"`
	Prerequisites []GraphEdgeDTO  `json:"prerequisites"`
	Claims        []GraphClaimDTO `json:"claims"`
}

func (a *API) graphSuggester() *advisor.GraphSuggester {
	return advisor.NewGraphSuggester(advisor.HTTPConfig{
		BaseURL: envDefault("LLM_BASE_URL", "https://api.openai.com/v1"),
		APIKey:  os.Getenv("LLM_API_KEY"),
		Model:   envDefault("LLM_MODEL", "gpt-4o-mini"),
	})
}

func envDefault(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
}

func (a *API) SuggestGraph(ctx context.Context, in GraphSuggestInput) (GraphDraftDTO, error) {
	if !AIPoweredGraph() {
		return GraphDraftDTO{}, ErrGraphFeatureDisabled
	}
	goalType, ok := ParseGoalType(strings.TrimSpace(in.GoalType))
	if !ok {
		return GraphDraftDTO{}, errors.New("invalid goal type")
	}
	goalText := strings.TrimSpace(in.GoalText)
	if goalText == "" {
		return GraphDraftDTO{}, errors.New("goal text required")
	}
	if err := a.requireValidGoal(ctx, goalType, goalText); err != nil {
		return GraphDraftDTO{}, err
	}
	raw, err := a.graphSuggester().Suggest(ctx, goalType, goalText)
	if err != nil {
		return GraphDraftDTO{}, err
	}
	return validateGraphDraft(raw)
}

func validateGraphDraft(raw advisor.GraphDraft) (GraphDraftDTO, error) {
	if len(raw.Skills) == 0 {
		return GraphDraftDTO{}, fmt.Errorf("%w: no skills", ErrGraphInvalidDraft)
	}
	nameNorm := make(map[string]string) // norm -> display
	var skills []GraphSkillDTO
	for _, sk := range raw.Skills {
		name := strings.TrimSpace(sk.Name)
		if name == "" {
			return GraphDraftDTO{}, fmt.Errorf("%w: empty skill name", ErrGraphInvalidDraft)
		}
		norm := learning.NormalizeSkillName(name)
		if prev, ok := nameNorm[norm]; ok {
			name = prev
		} else {
			nameNorm[norm] = name
		}
		lvl, err := parseGraphTargetLevel(sk.TargetLevel)
		if err != nil {
			return GraphDraftDTO{}, err
		}
		skills = append(skills, GraphSkillDTO{Name: name, TargetLevel: lvl.String()})
	}
	var edges []GraphEdgeDTO
	for _, e := range raw.Prerequisites {
		b := resolveGraphName(e.Before, nameNorm)
		after := resolveGraphName(e.After, nameNorm)
		if b == "" || after == "" {
			return GraphDraftDTO{}, fmt.Errorf("%w: prerequisite references unknown skill", ErrGraphInvalidDraft)
		}
		if b == after {
			return GraphDraftDTO{}, fmt.Errorf("%w: self prerequisite", ErrGraphInvalidDraft)
		}
		edges = append(edges, GraphEdgeDTO{Before: b, After: after})
	}
	learningEdges := make([]learning.Edge, 0, len(edges))
	ids := make(map[string]int64)
	i := int64(1)
	for norm := range nameNorm {
		ids[norm] = i
		i++
	}
	for _, e := range edges {
		bNorm := learning.NormalizeSkillName(e.Before)
		aNorm := learning.NormalizeSkillName(e.After)
		learningEdges = append(learningEdges, learning.Edge{Before: ids[bNorm], After: ids[aNorm]})
	}
	if _, err := learning.NewPrerequisiteGraph(learningEdges); err != nil {
		return GraphDraftDTO{}, fmt.Errorf("%w: %v", ErrGraphInvalidDraft, err)
	}
	var suggestions []string
	seenSug := make(map[string]struct{})
	for _, s := range raw.Suggestions {
		name := resolveGraphName(s, nameNorm)
		if name == "" {
			continue
		}
		norm := learning.NormalizeSkillName(name)
		if _, ok := seenSug[norm]; ok {
			continue
		}
		seenSug[norm] = struct{}{}
		suggestions = append(suggestions, name)
	}
	return GraphDraftDTO{
		Skills:        skills,
		Prerequisites: edges,
		Suggestions:   suggestions,
	}, nil
}

func resolveGraphName(raw string, nameNorm map[string]string) string {
	norm := learning.NormalizeSkillName(raw)
	if display, ok := nameNorm[norm]; ok {
		return display
	}
	return ""
}

func parseGraphTargetLevel(raw string) (learning.Level, error) {
	lvl, err := learning.ParseLevel(strings.ToLower(strings.TrimSpace(raw)))
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrGraphInvalidDraft, err)
	}
	if lvl < learning.LevelLearning {
		return learning.LevelLearning, nil
	}
	return lvl, nil
}

func (a *API) CommitGraph(ctx context.Context, profileID int64, in GraphCommitInput) error {
	if !AIPoweredGraph() {
		return ErrGraphFeatureDisabled
	}
	st, err := a.Service.Store.LoadDashboard(ctx, profileID)
	if err != nil {
		return err
	}
	if st.Profile.IsDemo {
		return errors.New("demo profile cannot use AI graph commit")
	}
	draft, err := validateGraphDraft(commitInputToAdvisor(in))
	if err != nil {
		return err
	}
	var storeSkills []store.AIGraphSkill
	for _, sk := range draft.Skills {
		lvl, err := parseProfileLevel(sk.TargetLevel)
		if err != nil {
			return err
		}
		storeSkills = append(storeSkills, store.AIGraphSkill{Name: sk.Name, TargetLevel: lvl})
	}
	var storeEdges []store.AIGraphEdge
	for _, e := range draft.Prerequisites {
		storeEdges = append(storeEdges, store.AIGraphEdge{Before: e.Before, After: e.After})
	}
	var claims []store.AIGraphClaim
	for _, c := range in.Claims {
		lvl, err := parseProfileLevel(c.Level)
		if err != nil {
			return err
		}
		claims = append(claims, store.AIGraphClaim{
			Name:  strings.TrimSpace(c.Name),
			Level: lvl,
			Years: c.Years,
		})
	}
	if err := a.Service.Store.CommitAIGraph(ctx, profileID, storeSkills, storeEdges, claims); err != nil {
		return err
	}
	before := a.pathNamesBefore(ctx, profileID)
	a.snapshotAfterMutation(ctx, profileID, before, "AI skill graph saved")
	return nil
}

func (a *API) profileUsesAIGraph(ctx context.Context, profileID int64) bool {
	st, err := a.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		return false
	}
	return st.Profile.UseAIGraph
}

func commitInputToAdvisor(in GraphCommitInput) advisor.GraphDraft {
	var d advisor.GraphDraft
	for _, sk := range in.Skills {
		d.Skills = append(d.Skills, struct {
			Name        string `json:"name"`
			TargetLevel string `json:"targetLevel"`
		}{Name: sk.Name, TargetLevel: sk.TargetLevel})
	}
	for _, e := range in.Prerequisites {
		d.Prerequisites = append(d.Prerequisites, struct {
			Before string `json:"before"`
			After  string `json:"after"`
		}{Before: e.Before, After: e.After})
	}
	return d
}
