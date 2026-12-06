package app

import (
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
)

func TestValidateGraphDraft_ok(t *testing.T) {
	raw := advisor.GraphDraft{
		Skills: []struct {
			Name        string `json:"name"`
			TargetLevel string `json:"targetLevel"`
		}{
			{Name: "Git", TargetLevel: "learning"},
			{Name: "Go", TargetLevel: "working"},
		},
		Prerequisites: []struct {
			Before string `json:"before"`
			After  string `json:"after"`
		}{
			{Before: "Git", After: "Go"},
		},
		Suggestions: []string{"Git"},
	}
	draft, err := validateGraphDraft(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(draft.Skills) != 2 || len(draft.Prerequisites) != 1 {
		t.Fatalf("draft: %+v", draft)
	}
	if len(draft.Suggestions) != 1 || draft.Suggestions[0] != "Git" {
		t.Fatalf("suggestions: %v", draft.Suggestions)
	}
}

func TestValidateGraphDraft_cycle(t *testing.T) {
	raw := advisor.GraphDraft{
		Skills: []struct {
			Name        string `json:"name"`
			TargetLevel string `json:"targetLevel"`
		}{
			{Name: "A", TargetLevel: "learning"},
			{Name: "B", TargetLevel: "learning"},
		},
		Prerequisites: []struct {
			Before string `json:"before"`
			After  string `json:"after"`
		}{
			{Before: "A", After: "B"},
			{Before: "B", After: "A"},
		},
	}
	_, err := validateGraphDraft(raw)
	if err == nil {
		t.Fatal("expected cycle error")
	}
}

func TestValidateGraphDraft_unknownEdge(t *testing.T) {
	raw := advisor.GraphDraft{
		Skills: []struct {
			Name        string `json:"name"`
			TargetLevel string `json:"targetLevel"`
		}{
			{Name: "Go", TargetLevel: "working"},
		},
		Prerequisites: []struct {
			Before string `json:"before"`
			After  string `json:"after"`
		}{
			{Before: "Git", After: "Go"},
		},
	}
	_, err := validateGraphDraft(raw)
	if err == nil {
		t.Fatal("expected unknown edge error")
	}
}
