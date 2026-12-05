package app

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

func testAdvisorAPI(t *testing.T) *API {
	t.Helper()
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
	id, err := st.EnsureDemoProfile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return &API{
		Service: &Service{
			Store:    st,
			Taxonomy: tax,
			Prereqs:  pg,
			Advisor:  &advisor.StaticAdvisor{},
		},
		ProfileID: id,
	}
}

func TestAcceptAdvisorReorderPersistsOrder(t *testing.T) {
	apiApp := testAdvisorAPI(t)
	ctx := context.Background()
	_, res, err := apiApp.Service.PlanForProfile(ctx, apiApp.ProfileID)
	if err != nil {
		t.Fatal(err)
	}
	keys := KeysFromSteps(res.Path)
	if len(keys) < 2 {
		t.Fatalf("need at least 2 path steps, got %d", len(keys))
	}
	move := keys[0].GraphID
	after := keys[1].GraphID
	if move == 0 || after == 0 {
		t.Skip("need graph skills on path")
	}

	if _, err := learning.ApplyReorderProposal(apiApp.Service.Prereqs, keys, move, after); err != nil {
		t.Skip(err)
	}
	payload, _ := json.Marshal(advisor.ProposalPayload{
		BridgeNotes: "test",
		Proposals: []advisor.Proposal{
			{Type: "reorder", GraphID: move, AfterGraph: after, Rationale: "demo"},
		},
		PathKeys: learning.PathKeyStrings(keys),
	})
	propID, err := apiApp.Service.Store.SaveProposal(ctx, apiApp.ProfileID, payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := apiApp.AcceptAdvisor(ctx, propID); err != nil {
		t.Fatal(err)
	}

	st, res2, err := apiApp.Service.PlanForProfile(ctx, apiApp.ProfileID)
	if err != nil {
		t.Fatal(err)
	}
	pathKeys := KeysFromSteps(res2.Path)
	expected, err := learning.ApplyReorderProposal(apiApp.Service.Prereqs, keys, move, after)
	if err != nil {
		t.Fatal(err)
	}
	for i := range expected {
		if pathKeys[i] != expected[i] {
			t.Fatalf("path[%d]=%v want %v full %v", i, pathKeys[i], expected[i], pathKeys)
		}
	}
	if len(st.SnapshotKeys) == 0 {
		t.Fatal("expected snapshot keys saved")
	}
	if len(res2.Diff.Moved) == 0 {
		t.Fatalf("expected moved in diff %+v", res2.Diff)
	}
}
