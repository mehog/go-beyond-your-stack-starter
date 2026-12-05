package learning

// EffectiveTargets merges goal template requirements (max per key) with user additions (override).
func EffectiveTargets(requirements, additions []Requirement) map[SkillKey]Level {
	targets := make(map[SkillKey]Level)
	for _, r := range requirements {
		if prev, ok := targets[r.Key]; !ok || r.TargetLevel > prev {
			targets[r.Key] = r.TargetLevel
		}
	}
	for _, r := range additions {
		targets[r.Key] = r.TargetLevel
	}
	return targets
}
