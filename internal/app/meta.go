package app

import (
	"sort"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

type NavItemDTO struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Route string `json:"route"`
}

type GraphPickDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type MetaDTO struct {
	Nav            []NavItemDTO   `json:"nav"`
	GraphPicks     []GraphPickDTO `json:"graphPicks"`
	GraphSkills    []GraphPickDTO `json:"graphSkills"`
	DemoReset      bool           `json:"demoResetEnabled"`
	AIGoalEnabled  bool           `json:"aiGoalEnabled"`
	AIPoweredGraph bool           `json:"aiPoweredGraph"`
	GoalTypes      []GoalTypeDTO  `json:"goalTypes"`
}

type GoalTypeDTO struct {
	Value           string `json:"value"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	DefaultGoalText string `json:"defaultGoalText"`
}

var defaultGraphPicks = []GraphPickDTO{
	{ID: 521, Name: "Playwright"},
	{ID: 88, Name: "Kubernetes"},
	{ID: 70, Name: "GraphQL"},
}

func (a *API) Meta() MetaDTO {
	return MetaDTO{
		Nav: []NavItemDTO{
			{Key: "overview", Label: "Overview", Route: "/"},
			{Key: "profile", Label: "Skill profile", Route: "/profile"},
			{Key: "gap", Label: "Gap analysis", Route: "/gap"},
			{Key: "path", Label: "Learning path", Route: "/path"},
			{Key: "progress", Label: "Progress", Route: "/progress"},
			{Key: "advisor", Label: "Advisor", Route: "/advisor"},
		},
		GraphPicks:     append([]GraphPickDTO(nil), defaultGraphPicks...),
		GraphSkills:    taxonomyPicks(a.Service.Taxonomy),
		DemoReset:      a.DemoResetEnabled,
		AIGoalEnabled:  AIGoalEnabled(),
		AIPoweredGraph: AIPoweredGraph(),
		GoalTypes: []GoalTypeDTO{
			goalTypeMeta("role", "Role", "Target a new job or title."),
			goalTypeMeta("project", "Project", "Build something specific, like a Go HTTP API."),
			goalTypeMeta("new_stack", "New stack", "Learn a technology outside your comfort zone."),
		},
	}
}

func goalTypeMeta(value, label, description string) GoalTypeDTO {
	text, _ := learning.GoalTemplateText(value)
	return GoalTypeDTO{
		Value:           value,
		Label:           label,
		Description:     description,
		DefaultGoalText: text,
	}
}

func taxonomyPicks(tax *learning.Taxonomy) []GraphPickDTO {
	if tax == nil {
		return nil
	}
	out := make([]GraphPickDTO, 0, len(tax.ByID))
	for _, sk := range tax.ByID {
		out = append(out, GraphPickDTO{ID: sk.ID, Name: sk.Name})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return out[i].ID < out[j].ID
		}
		return out[i].Name < out[j].Name
	})
	return out
}
