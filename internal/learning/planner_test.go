package learning

import (
	"testing"
)

func testPlanInput() PlanInput {
	tax, err := LoadTaxonomy()
	if err != nil {
		panic(err)
	}
	pg, err := NewPrerequisiteGraph(DefaultPrerequisites())
	if err != nil {
		panic(err)
	}
	profile := map[SkillKey]ProfileSkill{
		GraphKey(1):   {Key: GraphKey(1), Level: LevelWorking, Years: 4},
		GraphKey(4):   {Key: GraphKey(4), Level: LevelWorking, Years: 3},
		GraphKey(5):   {Key: GraphKey(5), Level: LevelWorking, Years: 3},
		GraphKey(233): {Key: GraphKey(233), Level: LevelLearning, Years: 2},
	}
	reqs := []Requirement{
		{Key: GraphKey(52), TargetLevel: LevelWorking},
		{Key: GraphKey(221), TargetLevel: LevelLearning},
		{Key: GraphKey(377), TargetLevel: LevelWorking},
		{Key: GraphKey(233), TargetLevel: LevelWorking},
		{Key: GraphKey(13), TargetLevel: LevelLearning},
	}
	return PlanInput{
		Taxonomy:      tax,
		Prereqs:       pg,
		CustomNames:   map[int64]string{},
		ProfileSkills: profile,
		Requirements:  reqs,
		Additions:     nil,
		Waivers:       map[SkillKey]struct{}{},
		Completions:   map[SkillKey]struct{}{},
		PreviousKeys:  nil,
	}
}

func TestPlanProducesGapAndStableOrder(t *testing.T) {
	in := testPlanInput()
	res, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Gap) == 0 {
		t.Fatal("expected gap skills")
	}
	res2, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.Path) != len(res.Path) {
		t.Fatalf("unstable path length %d vs %d", len(res2.Path), len(res.Path))
	}
	for i := range res.Path {
		if res.Path[i].Key != res2.Path[i].Key {
			t.Fatalf("unstable order at %d", i)
		}
	}
	ids := graphOrder(res.Path)
	if err := in.Prereqs.ValidateOrder(ids); err != nil {
		t.Fatal(err)
	}
}

func graphOrder(steps []PathStep) []int64 {
	var ids []int64
	for _, s := range steps {
		if s.Key.GraphID != 0 {
			ids = append(ids, s.Key.GraphID)
		}
	}
	return ids
}

func TestCompletionPreservedAndNextStep(t *testing.T) {
	in := testPlanInput()
	first, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	if first.NextKey == nil {
		t.Fatal("expected next key")
	}
	in.Completions[*first.NextKey] = struct{}{}
	in.PreviousKeys = keysFromPath(first.Path)
	second, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, step := range second.Path {
		if step.Key == *first.NextKey && !step.Completed {
			t.Fatal("completed step should stay completed")
		}
		if step.Key == *first.NextKey && step.Completed {
			found = true
		}
	}
	if !found {
		t.Fatal("missing completed step on path")
	}
	if second.NextKey != nil && *second.NextKey == *first.NextKey {
		t.Fatal("next should advance")
	}
}

func TestWaiveDocker(t *testing.T) {
	in := testPlanInput()
	in.Waivers[GraphKey(13)] = struct{}{}
	res, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range res.Path {
		if s.Key.GraphID == 13 {
			t.Fatal("docker should be waived")
		}
	}
}

func TestCannotWaiveHardPrerequisite(t *testing.T) {
	in := testPlanInput()
	in.Waivers[GraphKey(221)] = struct{}{}
	_, err := Plan(in)
	if err == nil {
		t.Fatal("expected error waiving API while REST required")
	}
}

func keysFromPath(steps []PathStep) []SkillKey {
	out := make([]SkillKey, len(steps))
	for i, s := range steps {
		out[i] = s.Key
	}
	return out
}
