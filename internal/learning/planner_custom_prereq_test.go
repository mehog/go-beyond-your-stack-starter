package learning

import "testing"

func TestPlan_customPrereqsOrdersPath(t *testing.T) {
	tax, err := LoadTaxonomy()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := NewPrerequisiteGraph(DefaultPrerequisites())
	if err != nil {
		t.Fatal(err)
	}
	custom := map[int64]string{1: "Git", 2: "Go"}
	cpg, err := NewPrerequisiteGraph([]Edge{{Before: 1, After: 2}})
	if err != nil {
		t.Fatal(err)
	}
	in := PlanInput{
		Taxonomy:      tax,
		Prereqs:       pg,
		CustomPrereqs: cpg,
		CustomNames:   custom,
		Requirements: []Requirement{
			{Key: CustomKey(1), TargetLevel: LevelWorking},
			{Key: CustomKey(2), TargetLevel: LevelWorking},
		},
		ProfileSkills: map[SkillKey]ProfileSkill{
			CustomKey(1): {Key: CustomKey(1), Level: LevelWorking},
		},
	}
	res, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Path) != 1 {
		t.Fatalf("path len %d", len(res.Path))
	}
	if res.Path[0].Key.CustomID != 2 {
		t.Fatalf("expected Go on path, got %+v", res.Path[0].Key)
	}
}

func TestPlan_customPrereqs_claimAtTargetSkipsGap(t *testing.T) {
	tax, _ := LoadTaxonomy()
	pg, _ := NewPrerequisiteGraph(DefaultPrerequisites())
	cpg, _ := NewPrerequisiteGraph(nil)
	in := PlanInput{
		Taxonomy:      tax,
		Prereqs:       pg,
		CustomPrereqs: cpg,
		CustomNames:   map[int64]string{1: "Go"},
		Requirements:  []Requirement{{Key: CustomKey(1), TargetLevel: LevelWorking}},
		ProfileSkills: map[SkillKey]ProfileSkill{
			CustomKey(1): {Key: CustomKey(1), Level: LevelWorking},
		},
	}
	res, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Gap) != 0 {
		t.Fatalf("gap %+v", res.Gap)
	}
}
