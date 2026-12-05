package learning

// ValidateWaive returns an error if adding waive to in would make Plan fail.
func ValidateWaive(in PlanInput, waive SkillKey) error {
	trial := in
	if trial.Waivers == nil {
		trial.Waivers = make(map[SkillKey]struct{})
	} else {
		copyW := make(map[SkillKey]struct{}, len(trial.Waivers)+1)
		for k, v := range trial.Waivers {
			copyW[k] = v
		}
		trial.Waivers = copyW
	}
	trial.Waivers[waive] = struct{}{}
	_, err := Plan(trial)
	return err
}
