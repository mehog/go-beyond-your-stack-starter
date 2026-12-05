package learning

import "slices"

// Goal template requirements are deterministic gaps per goal type (D3); applied on welcome finish.

// GoalTemplateText is the canned goal sentence when AI goal mode is off.
func GoalTemplateText(goalType string) (string, bool) {
	switch goalType {
	case "project":
		return "Build a production-ready Go HTTP API", true
	case "role":
		return "Become a backend engineer with Go, REST, and Docker", true
	case "new_stack":
		return "Learn GraphQL, Kubernetes, and Playwright", true
	default:
		return "", false
	}
}

var projectGoalTemplate = []struct {
	GraphID int64
	Level   Level
}{
	{52, LevelWorking},
	{221, LevelLearning},
	{377, LevelWorking},
	{233, LevelWorking},
	{13, LevelLearning},
}

var roleGoalTemplate = []struct {
	GraphID int64
	Level   Level
}{
	{52, LevelWorking},
	{221, LevelWorking},
	{377, LevelWorking},
	{71, LevelLearning},
	{13, LevelLearning},
}

var newStackGoalTemplate = []struct {
	GraphID int64
	Level   Level
}{
	{70, LevelLearning},
	{88, LevelLearning},
	{521, LevelLearning},
}

// GoalTemplateRequirements returns graph goal requirements for a known goal type.
func GoalTemplateRequirements(goalType string) ([]Requirement, bool) {
	var rows []struct {
		GraphID int64
		Level   Level
	}
	switch goalType {
	case "project":
		rows = projectGoalTemplate
	case "role":
		rows = roleGoalTemplate
	case "new_stack":
		rows = newStackGoalTemplate
	default:
		return nil, false
	}
	out := make([]Requirement, len(rows))
	for i, r := range rows {
		out[i] = Requirement{Key: GraphKey(r.GraphID), TargetLevel: r.Level}
	}
	return out, true
}

// GoalTemplateGraphIDs returns sorted graph IDs in the template (for tests).
func GoalTemplateGraphIDs(goalType string) ([]int64, bool) {
	reqs, ok := GoalTemplateRequirements(goalType)
	if !ok {
		return nil, false
	}
	ids := make([]int64, len(reqs))
	for i, r := range reqs {
		ids[i] = r.Key.GraphID
	}
	slices.Sort(ids)
	return ids, true
}
