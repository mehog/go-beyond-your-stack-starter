package learning

import "testing"

func TestLegalReorderMovesRespectsPrerequisites(t *testing.T) {
	in := testPlanInput()
	res, err := Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	keys := pathKeys(res.Path)
	pg := in.Prereqs
	moves := LegalReorderMoves(pg, keys)
	if len(moves) == 0 {
		t.Skip("demo path has no alternative legal orders")
	}
	for _, m := range moves {
		newKeys, err := ApplyReorderProposal(pg, keys, m.MoveGraphID, m.AfterGraphID)
		if err != nil {
			t.Fatalf("legal move %+v failed: %v", m, err)
		}
		if err := pg.ValidateOrder(graphIDsFromKeys(newKeys)); err != nil {
			t.Fatalf("move %+v order invalid: %v", m, err)
		}
	}
	for _, m := range moves {
		if m.MoveGraphID == 52 && m.AfterGraphID == 0 {
			// Golang before Git violates edge 233 -> 52 when both are on the path.
			pos := make(map[int64]int)
			for i, id := range graphIDsFromKeys(keys) {
				pos[id] = i
			}
			if _, hasGit := pos[233]; hasGit {
				t.Fatal("moving Golang to the front should not be legal when Git is on the path")
			}
		}
	}
}
