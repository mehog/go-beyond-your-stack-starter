package learning

import "testing"

func TestPlanHonorsSavedPathOrder(t *testing.T) {
	in := testPlanInput()
	first, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	keys := pathKeys(first.Path)
	var graph []SkillKey
	for _, k := range keys {
		if k.GraphID != 0 {
			graph = append(graph, k)
		}
	}
	if len(graph) < 2 {
		t.Skip("need two graph skills on path")
	}
	reordered, err := ApplyReorderProposal(in.Prereqs, keys, graph[0].GraphID, graph[1].GraphID)
	if err != nil {
		t.Skip(err)
	}
	in.PathOrderKeys = reordered
	in.PreviousKeys = keys
	second, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Path) != len(keys) {
		t.Fatalf("path length %d vs %d", len(second.Path), len(keys))
	}
	for i := range reordered {
		if second.Path[i].Key != reordered[i] {
			t.Fatalf("at %d expected %v got %v", i, reordered[i], second.Path[i].Key)
		}
	}
	if len(second.Diff.Moved) == 0 {
		t.Fatalf("expected moved diff, got %+v", second.Diff)
	}
}

func pathKeys(steps []PathStep) []SkillKey {
	out := make([]SkillKey, len(steps))
	for i, s := range steps {
		out[i] = s.Key
	}
	return out
}
