package learning

// GraphRequiredIDs returns graph skill IDs that are still below their target levels
// after merging requirements, additions, and applying existing waivers (before any new waive).
func GraphRequiredIDs(in PlanInput) map[int64]struct{} {
	targets := EffectiveTargets(in.Requirements, in.Additions)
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
