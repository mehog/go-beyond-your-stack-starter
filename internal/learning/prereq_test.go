package learning

import "testing"

func TestHardDependentsAPIBeforeREST(t *testing.T) {
	pg, err := NewPrerequisiteGraph(DefaultPrerequisites())
	if err != nil {
		t.Fatal(err)
	}
	required := map[int64]struct{}{377: {}}
	deps := pg.HardDependents(required, 221)
	if len(deps) != 1 || deps[0] != 377 {
		t.Fatalf("expected REST API dependent, got %v", deps)
	}
}
