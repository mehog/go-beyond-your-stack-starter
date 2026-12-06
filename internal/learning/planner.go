package learning

import (
	"fmt"
	"sort"
)

type Requirement struct {
	Key         SkillKey
	TargetLevel Level
}

type ProfileSkill struct {
	Key   SkillKey
	Level Level
	Years float64
}

type PathStep struct {
	Key           SkillKey
	Name          string
	Task          string
	TargetLevel   Level
	CurrentLevel  Level
	Minutes       int
	Completed     bool
	Prerequisites []string
}

type PathDiff struct {
	Added            []string
	Dropped          []string
	Moved            []string
	RetainedComplete []string
}

type PlanInput struct {
	Taxonomy      *Taxonomy
	Prereqs       *PrerequisiteGraph
	CustomNames   map[int64]string
	ProfileSkills map[SkillKey]ProfileSkill
	Requirements  []Requirement
	Additions     []Requirement
	Waivers       map[SkillKey]struct{}
	Completions   map[SkillKey]struct{}
	PathOrderKeys []SkillKey         // saved path order (snapshot_json)
	PreviousKeys  []SkillKey         // diff baseline (previous_json)
	CustomPrereqs *PrerequisiteGraph // per-profile AI graph edges (custom skill ids); nil = legacy behavior
}

type PlanResult struct {
	Gap           []PathStep
	Path          []PathStep
	NextKey       *SkillKey
	TotalMinutes  int
	RemainingMins int
	Diff          PathDiff
}

func Plan(in PlanInput) (PlanResult, error) {
	if in.Taxonomy == nil || in.Prereqs == nil {
		return PlanResult{}, fmt.Errorf("taxonomy and prerequisites required")
	}
	targets := EffectiveTargets(in.Requirements, in.Additions)
	for key := range in.Waivers {
		delete(targets, key)
	}

	graphRequired := GraphRequiredIDs(in)
	var customRequired map[int64]struct{}
	if in.CustomPrereqs != nil {
		customRequired = CustomRequiredIDs(in)
		closure := in.CustomPrereqs.ClosureFor(customRequired)
		for id := range closure {
			key := CustomKey(id)
			if _, ok := targets[key]; !ok {
				targets[key] = LevelWorking
			}
		}
	} else {
		closure := in.Prereqs.ClosureFor(graphRequired)
		for id := range closure {
			key := GraphKey(id)
			if _, ok := targets[key]; !ok {
				targets[key] = LevelWorking
			}
		}
	}
	for key := range in.Waivers {
		if key.GraphID != 0 && in.Prereqs.HasHardDependent(graphRequired, key.GraphID) {
			return PlanResult{}, fmt.Errorf("cannot waive %s: still required as prerequisite", in.Taxonomy.Name(key, in.CustomNames))
		}
		if key.CustomID != 0 && in.CustomPrereqs != nil && in.CustomPrereqs.HasHardDependent(customRequired, key.CustomID) {
			return PlanResult{}, fmt.Errorf("cannot waive %s: still required as prerequisite", in.Taxonomy.Name(key, in.CustomNames))
		}
		delete(targets, key)
	}

	var gapKeys []SkillKey
	for key, target := range targets {
		cur := LevelNone
		if ps, ok := in.ProfileSkills[key]; ok {
			cur = ps.Level
		}
		if cur < target {
			gapKeys = append(gapKeys, key)
		}
	}
	sort.Slice(gapKeys, func(i, j int) bool {
		return in.Taxonomy.Name(gapKeys[i], in.CustomNames) < in.Taxonomy.Name(gapKeys[j], in.CustomNames)
	})

	var gap []PathStep
	for _, key := range gapKeys {
		step, err := in.buildStep(key, targets[key])
		if err != nil {
			return PlanResult{}, err
		}
		gap = append(gap, step)
	}

	ordered, err := in.orderPath(gapKeys, targets)
	if err != nil {
		return PlanResult{}, err
	}

	prevComplete := make(map[SkillKey]struct{})
	for _, key := range in.PreviousKeys {
		if _, ok := in.Completions[key]; ok {
			prevComplete[key] = struct{}{}
		}
	}

	var path []PathStep
	totalMins := 0
	remainingMins := 0
	var nextKey *SkillKey
	for _, key := range ordered {
		step, err := in.buildStep(key, targets[key])
		if err != nil {
			return PlanResult{}, err
		}
		if _, ok := in.Completions[key]; ok {
			step.Completed = true
		}
		path = append(path, step)
		totalMins += step.Minutes
		if !step.Completed {
			remainingMins += step.Minutes
			if nextKey == nil {
				k := key
				nextKey = &k
			}
		}
	}

	diff := diffPath(in, path, prevComplete)
	return PlanResult{
		Gap:           gap,
		Path:          path,
		NextKey:       nextKey,
		TotalMinutes:  totalMins,
		RemainingMins: remainingMins,
		Diff:          diff,
	}, nil
}

// BuildStep builds a display/plan step for a key and target level.
func BuildStep(in PlanInput, key SkillKey, target Level) (PathStep, error) {
	return in.buildStep(key, target)
}

func (in PlanInput) buildStep(key SkillKey, target Level) (PathStep, error) {
	cur := LevelNone
	years := 0.0
	if ps, ok := in.ProfileSkills[key]; ok {
		cur = ps.Level
		years = ps.Years
	}
	_ = years
	name := in.Taxonomy.Name(key, in.CustomNames)
	var prereqNames []string
	switch {
	case key.CustomID != 0 && in.CustomPrereqs != nil:
		for _, b := range in.CustomPrereqs.DirectBefore(key.CustomID) {
			if name, ok := in.CustomNames[b]; ok {
				prereqNames = append(prereqNames, name)
			}
		}
		sort.Strings(prereqNames)
	case key.GraphID != 0:
		for _, b := range in.Prereqs.DirectBefore(key.GraphID) {
			prereqNames = append(prereqNames, in.Taxonomy.ByID[b].Name)
		}
		sort.Strings(prereqNames)
	}
	return PathStep{
		Key:           key,
		Name:          name,
		Task:          PracticeTask(in.Taxonomy, key, in.CustomNames),
		TargetLevel:   target,
		CurrentLevel:  cur,
		Minutes:       MinutesToCloseGap(cur, target),
		Prerequisites: prereqNames,
	}, nil
}

func (in PlanInput) orderPath(keys []SkillKey, targets map[SkillKey]Level) ([]SkillKey, error) {
	want := make(map[SkillKey]struct{}, len(keys))
	for _, k := range keys {
		want[k] = struct{}{}
	}
	if ordered, ok := in.orderFromSavedHint(want); ok {
		return ordered, nil
	}

	graphIDs := make([]int64, 0)
	graphSet := make(map[int64]SkillKey)
	var customs []SkillKey
	for _, k := range keys {
		if k.GraphID != 0 {
			graphIDs = append(graphIDs, k.GraphID)
			graphSet[k.GraphID] = k
		} else {
			customs = append(customs, k)
		}
	}
	sort.Slice(graphIDs, func(i, j int) bool {
		return in.Taxonomy.ByID[graphIDs[i]].Name < in.Taxonomy.ByID[graphIDs[j]].Name
	})
	var out []SkillKey
	if len(graphIDs) > 0 {
		orderedGraph, err := topoSort(in.Prereqs, graphIDs)
		if err != nil {
			return nil, err
		}
		for _, id := range orderedGraph {
			out = append(out, graphSet[id])
		}
	}
	if in.CustomPrereqs != nil && len(customs) > 0 {
		customIDs := make([]int64, len(customs))
		customSet := make(map[int64]SkillKey, len(customs))
		for i, k := range customs {
			customIDs[i] = k.CustomID
			customSet[k.CustomID] = k
		}
		sort.Slice(customIDs, func(i, j int) bool {
			return in.CustomNames[customIDs[i]] < in.CustomNames[customIDs[j]]
		})
		orderedCustom, err := topoSort(in.CustomPrereqs, customIDs)
		if err != nil {
			return nil, err
		}
		for _, id := range orderedCustom {
			out = append(out, customSet[id])
		}
	} else {
		sort.Slice(customs, func(i, j int) bool {
			return in.Taxonomy.Name(customs[i], in.CustomNames) < in.Taxonomy.Name(customs[j], in.CustomNames)
		})
		out = append(out, customs...)
	}
	return out, nil
}

func (in PlanInput) orderFromSavedHint(want map[SkillKey]struct{}) ([]SkillKey, bool) {
	if len(in.PathOrderKeys) == 0 {
		return nil, false
	}
	seen := make(map[SkillKey]struct{})
	var out []SkillKey
	for _, k := range in.PathOrderKeys {
		if _, need := want[k]; !need {
			continue
		}
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	var remaining []SkillKey
	for k := range want {
		if _, ok := seen[k]; !ok {
			remaining = append(remaining, k)
		}
	}
	if len(remaining) > 0 {
		subIn := in
		subIn.PathOrderKeys = nil
		tail, err := subIn.orderPath(remaining, nil)
		if err != nil {
			return nil, false
		}
		out = append(out, tail...)
	}
	if len(out) != len(want) {
		return nil, false
	}
	ids := graphIDsFromKeys(out)
	if len(ids) > 0 {
		if err := in.Prereqs.ValidateOrder(ids); err != nil {
			return nil, false
		}
	}
	cids := customIDsFromKeys(out)
	if len(cids) > 0 && in.CustomPrereqs != nil {
		if err := in.CustomPrereqs.ValidateOrder(cids); err != nil {
			return nil, false
		}
	}
	return out, true
}

func customIDsFromKeys(keys []SkillKey) []int64 {
	var ids []int64
	for _, k := range keys {
		if k.CustomID != 0 {
			ids = append(ids, k.CustomID)
		}
	}
	return ids
}

func graphIDsFromKeys(keys []SkillKey) []int64 {
	var ids []int64
	for _, k := range keys {
		if k.GraphID != 0 {
			ids = append(ids, k.GraphID)
		}
	}
	return ids
}

func topoSort(pg *PrerequisiteGraph, nodes []int64) ([]int64, error) {
	set := make(map[int64]struct{}, len(nodes))
	for _, n := range nodes {
		set[n] = struct{}{}
	}
	indeg := make(map[int64]int, len(nodes))
	adj := make(map[int64][]int64)
	for _, n := range nodes {
		indeg[n] = 0
	}
	for _, e := range pg.edges {
		if _, ok := set[e.Before]; !ok {
			continue
		}
		if _, ok := set[e.After]; !ok {
			continue
		}
		adj[e.Before] = append(adj[e.Before], e.After)
		indeg[e.After]++
	}
	var q []int64
	for _, n := range nodes {
		if indeg[n] == 0 {
			q = append(q, n)
		}
	}
	sort.Slice(q, func(i, j int) bool { return q[i] < q[j] })
	var sorted []int64
	for len(q) > 0 {
		n := q[0]
		q = q[1:]
		sorted = append(sorted, n)
		for _, m := range adj[n] {
			indeg[m]--
			if indeg[m] == 0 {
				q = append(q, m)
			}
		}
		sort.Slice(q, func(i, j int) bool { return q[i] < q[j] })
	}
	if len(sorted) != len(nodes) {
		return nil, fmt.Errorf("could not order skills (cycle or missing node)")
	}
	return sorted, nil
}

func diffPath(in PlanInput, path []PathStep, prevComplete map[SkillKey]struct{}) PathDiff {
	prevPos := make(map[SkillKey]int)
	for i, k := range in.PreviousKeys {
		prevPos[k] = i
	}
	currPos := make(map[SkillKey]int)
	currNames := make(map[SkillKey]string)
	for i, step := range path {
		currPos[step.Key] = i
		currNames[step.Key] = step.Name
	}
	var added, dropped, moved, retained []string
	for k, i := range currPos {
		if _, ok := prevPos[k]; !ok {
			added = append(added, currNames[k])
		} else if prevPos[k] != i {
			moved = append(moved, fmt.Sprintf("%s (%d→%d)", currNames[k], prevPos[k]+1, i+1))
		}
		if step := path[i]; step.Completed {
			if _, was := prevComplete[k]; was {
				retained = append(retained, currNames[k])
			}
		}
	}
	for k := range prevPos {
		if _, ok := currPos[k]; !ok {
			dropped = append(dropped, in.Taxonomy.Name(k, in.CustomNames))
		}
	}
	sort.Strings(added)
	sort.Strings(dropped)
	sort.Strings(moved)
	sort.Strings(retained)
	return PathDiff{Added: added, Dropped: dropped, Moved: moved, RetainedComplete: retained}
}

// ApplyReorderProposal validates and returns a new key order for graph skills in the path.
func ApplyReorderProposal(pg *PrerequisiteGraph, keys []SkillKey, moveGraphID int64, afterGraphID int64) ([]SkillKey, error) {
	ids := make([]int64, 0, len(keys))
	idToKey := make(map[int64]SkillKey)
	for _, k := range keys {
		if k.GraphID == 0 {
			continue
		}
		ids = append(ids, k.GraphID)
		idToKey[k.GraphID] = k
	}
	if _, ok := idToKey[moveGraphID]; !ok {
		return nil, fmt.Errorf("skill %d not on path", moveGraphID)
	}
	newIDs := make([]int64, 0, len(ids))
	inserted := false
	for _, id := range ids {
		if id == moveGraphID {
			continue
		}
		newIDs = append(newIDs, id)
		if id == afterGraphID {
			newIDs = append(newIDs, moveGraphID)
			inserted = true
		}
	}
	if afterGraphID == 0 {
		newIDs = append([]int64{moveGraphID}, newIDs...)
		inserted = true
	} else if !inserted {
		return nil, fmt.Errorf("after skill %d not on path", afterGraphID)
	}
	if err := pg.ValidateOrder(newIDs); err != nil {
		return nil, err
	}
	out := make([]SkillKey, 0, len(keys))
	for _, id := range newIDs {
		out = append(out, idToKey[id])
	}
	for _, k := range keys {
		if k.GraphID == 0 {
			out = append(out, k)
		}
	}
	return out, nil
}
