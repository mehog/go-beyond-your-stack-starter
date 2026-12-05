package learning

// GraphRequiredIDs returns graph skill IDs that are still below their target levels
// after merging requirements, additions, and applying existing waivers (before any new waive).
func GraphRequiredIDs(in PlanInput) map[int64]struct{} {
	targets := make(map[SkillKey]Level)
	mergeTarget := func(req Requirement) {
		if prev, ok := targets[req.Key]; !ok || req.TargetLevel > prev {
			targets[req.Key] = req.TargetLevel
		}
	}
	for _, r := range in.Requirements {
		mergeTarget(r)
	}
	for _, r := range in.Additions {
		mergeTarget(r)
	}
	for key := range in.Waivers {
		delete(targets, key)
	}

	out := make(map[int64]struct{})
	for key, lvl := range targets {
		if key.GraphID == 0 {
			continue
		}
		cur := LevelNone
		if ps, ok := in.ProfileSkills[key]; ok {
			cur = ps.Level
		}
		if cur < lvl {
			out[key.GraphID] = struct{}{}
		}
	}
	return out
}
