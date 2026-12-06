package app

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

func TestLoadDashboardProfileSkillsEmptyArrayNotNull(t *testing.T) {
	tax, err := learning.LoadTaxonomy()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := learning.NewPrerequisiteGraph(learning.DefaultPrerequisites())
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	pid, err := st.RegisterAccount(ctx, "empty-skills@example.com")
	if err != nil {
		t.Fatal(err)
	}
	apiApp := &API{
		Service: &Service{Store: st, Taxonomy: tax, Prereqs: pg, Advisor: &advisor.StaticAdvisor{}},
	}
	d, err := apiApp.LoadDashboard(ctx, pid)
	if err != nil {
		t.Fatal(err)
	}
	if d.ProfileSkills == nil {
		t.Fatal("expected non-nil profileSkills slice")
	}
	if len(d.ProfileSkills) != 0 {
		t.Fatalf("expected empty skills, got %d", len(d.ProfileSkills))
	}
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) == "" {
		t.Fatal("empty json")
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	sk, ok := m["profileSkills"].([]any)
	if !ok {
		t.Fatalf("profileSkills json type %T", m["profileSkills"])
	}
	if sk == nil {
		t.Fatal("profileSkills encoded as null")
	}
}

func TestLoadDashboardDemoProfileIsDemo(t *testing.T) {
	apiApp, profileID := testAdvisorAPI(t)
	d, err := apiApp.LoadDashboard(context.Background(), profileID)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Profile.IsDemo {
		t.Fatal("expected demo profile isDemo")
	}
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"isDemo":true`) {
		t.Fatalf("json %s", raw)
	}
}

func TestLoadDashboardPreservesPendingProposalPreview(t *testing.T) {
	tax, err := learning.LoadTaxonomy()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := learning.NewPrerequisiteGraph(learning.DefaultPrerequisites())
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	pid, err := st.EnsureDemoProfile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(advisor.ProposalPayload{
		BridgeNotes: "bridge",
		Title:       "Move Kubernetes to after Playwright",
		Before:      []string{"GraphQL", "Kubernetes", "Playwright"},
		After:       []string{"GraphQL", "Playwright", "Kubernetes"},
		Proposals:   []advisor.Proposal{{Type: "reorder", GraphID: 88, AfterGraph: 521, Rationale: "demo"}},
	})
	if _, err := st.SaveProposal(context.Background(), pid, payload); err != nil {
		t.Fatal(err)
	}
	apiApp := &API{
		Service: &Service{
			Store:    st,
			Taxonomy: tax,
			Prereqs:  pg,
			Advisor:  &advisor.StaticAdvisor{},
		},
	}
	d, err := apiApp.LoadDashboard(context.Background(), pid)
	if err != nil {
		t.Fatal(err)
	}
	if d.PendingProposal == nil || d.PendingProposal.Title == "" {
		t.Fatal("expected pending proposal title")
	}
	if d.PendingProposal.Before == nil || len(d.PendingProposal.After) != 3 {
		t.Fatalf("preview %+v", d.PendingProposal)
	}
}
