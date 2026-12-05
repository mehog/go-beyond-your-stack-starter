package learning

import "fmt"

// ReorderMove is a legal advisor reorder: place MoveGraphID after AfterGraphID (0 = front).
type ReorderMove struct {
	MoveGraphID  int64
	AfterGraphID int64
}

func (m ReorderMove) Key() string {
	return fmt.Sprintf("%d:%d", m.MoveGraphID, m.AfterGraphID)
}

// LegalReorderMoves lists non–no-op reorders on the path that satisfy prerequisites.
func LegalReorderMoves(pg *PrerequisiteGraph, keys []SkillKey) []ReorderMove {
	ids := graphIDsFromKeys(keys)
	if len(ids) < 2 {
		return nil
	}
	var moves []ReorderMove
	seen := make(map[string]struct{})
	for _, moveID := range ids {
		afterCandidates := []int64{0}
		for _, id := range ids {
			if id != moveID {
				afterCandidates = append(afterCandidates, id)
			}
		}
		for _, afterID := range afterCandidates {
			newKeys, err := ApplyReorderProposal(pg, keys, moveID, afterID)
			if err != nil {
				continue
			}
			if sameGraphOrder(keys, newKeys) {
				continue
			}
			m := ReorderMove{MoveGraphID: moveID, AfterGraphID: afterID}
			if _, ok := seen[m.Key()]; ok {
				continue
			}
			seen[m.Key()] = struct{}{}
			moves = append(moves, m)
		}
	}
	return moves
}

func sameGraphOrder(a, b []SkillKey) bool {
	ga := graphIDsFromKeys(a)
	gb := graphIDsFromKeys(b)
	if len(ga) != len(gb) {
		return false
	}
	for i := range ga {
		if ga[i] != gb[i] {
			return false
		}
	}
	return true
}

// PathKeyStrings encodes path keys for proposal fingerprints.
func PathKeyStrings(keys []SkillKey) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = k.String()
	}
	return out
}

// ReorderTitle is a human heading for a reorder move.
func ReorderTitle(names func(int64) string, moveGraphID, afterGraphID int64) string {
	move := names(moveGraphID)
	if move == "" {
		move = fmt.Sprintf("skill %d", moveGraphID)
	}
	if afterGraphID == 0 {
		return fmt.Sprintf("Move %s to the front", move)
	}
	after := names(afterGraphID)
	if after == "" {
		after = fmt.Sprintf("skill %d", afterGraphID)
	}
	return fmt.Sprintf("Move %s to after %s", move, after)
}
