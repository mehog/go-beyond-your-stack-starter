package learning

import "testing"

func TestEffectiveTargetsUserAdditionOverridesTemplate(t *testing.T) {
	reqs := []Requirement{
		{Key: GraphKey(377), TargetLevel: LevelWorking},
	}
	adds := []Requirement{
		{Key: GraphKey(377), TargetLevel: LevelLearning},
	}
	targets := EffectiveTargets(reqs, adds)
	if targets[GraphKey(377)] != LevelLearning {
		t.Fatalf("expected learning override, got %v", targets[GraphKey(377)])
	}
}

func TestPracticeTaskCustomFallback(t *testing.T) {
	tax := &Taxonomy{ByID: map[int64]GraphSkill{}, ByName: map[string]int64{}}
	key := CustomKey(9)
	msg := PracticeTask(tax, key, map[int64]string{9: "TypeScript"})
	if msg == "" {
		t.Fatal("expected non-empty task")
	}
}
