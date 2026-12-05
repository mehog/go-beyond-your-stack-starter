package learning

import (
	"fmt"
	"sort"
)

// Edge is a hard prerequisite: Before must be satisfied before After.
// OrderViolationError is returned when a path order breaks a hard prerequisite edge.
type OrderViolationError struct {
	Before int64
	After  int64
}

func (e *OrderViolationError) Error() string {
	return fmt.Sprintf("skill %d must come before %d", e.Before, e.After)
}

type Edge struct {
	Before int64
	After  int64
}

// DefaultPrerequisites are demo-relevant hard edges (not taxonomy parent_id).
func DefaultPrerequisites() []Edge {
	return []Edge{
		{Before: 221, After: 377}, // API before REST API
		{Before: 233, After: 52},  // Git before Golang
		{Before: 52, After: 377},  // Golang before REST API (project path)
	}
}

type PrerequisiteGraph struct {
	edges []Edge
	// after -> list of before
	before map[int64][]int64
}

func NewPrerequisiteGraph(edges []Edge) (*PrerequisiteGraph, error) {
	pg := &PrerequisiteGraph{
		edges:  append([]Edge(nil), edges...),
		before: make(map[int64][]int64),
	}
	for _, e := range edges {
		pg.before[e.After] = append(pg.before[e.After], e.Before)
	}
	if err := pg.detectCycles(); err != nil {
		return nil, err
	}
	return pg, nil
}

func (pg *PrerequisiteGraph) detectCycles() error {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	nodes := make(map[int64]int)
	for _, e := range pg.edges {
		nodes[e.Before] = white
		nodes[e.After] = white
	}
	var visit func(int64) error
	visit = func(n int64) error {
		switch nodes[n] {
		case black:
			return nil
		case gray:
			return fmt.Errorf("prerequisite cycle involving skill %d", n)
		default:
			nodes[n] = gray
		}
		for _, after := range pg.edges {
			if after.Before == n {
				if err := visit(after.After); err != nil {
					return err
				}
			}
		}
		nodes[n] = black
		return nil
	}
	for n := range nodes {
		if nodes[n] == white {
			if err := visit(n); err != nil {
				return err
			}
		}
	}
	return nil
}

func (pg *PrerequisiteGraph) DirectBefore(graphID int64) []int64 {
	return append([]int64(nil), pg.before[graphID]...)
}

func (pg *PrerequisiteGraph) ClosureFor(graphIDs map[int64]struct{}) map[int64]struct{} {
	out := make(map[int64]struct{})
	var add func(int64)
	add = func(id int64) {
		if _, ok := out[id]; ok {
			return
		}
		out[id] = struct{}{}
		for _, b := range pg.before[id] {
			add(b)
		}
	}
	for id := range graphIDs {
		add(id)
	}
	return out
}

func (pg *PrerequisiteGraph) ValidateOrder(order []int64) error {
	pos := make(map[int64]int, len(order))
	for i, id := range order {
		pos[id] = i
	}
	for _, e := range pg.edges {
		if _, needBefore := pos[e.Before]; !needBefore {
			continue
		}
		if _, needAfter := pos[e.After]; !needAfter {
			continue
		}
		if pos[e.Before] > pos[e.After] {
			return &OrderViolationError{Before: e.Before, After: e.After}
		}
	}
	return nil
}

func (pg *PrerequisiteGraph) HasHardDependent(required map[int64]struct{}, waiveID int64) bool {
	return len(pg.HardDependents(required, waiveID)) > 0
}

// HardDependents lists required graph skills that still depend on waiveID as a hard prerequisite.
func (pg *PrerequisiteGraph) HardDependents(required map[int64]struct{}, waiveID int64) []int64 {
	var out []int64
	seen := make(map[int64]struct{})
	for id := range required {
		for _, b := range pg.before[id] {
			if b == waiveID {
				if _, ok := seen[id]; ok {
					continue
				}
				seen[id] = struct{}{}
				out = append(out, id)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
