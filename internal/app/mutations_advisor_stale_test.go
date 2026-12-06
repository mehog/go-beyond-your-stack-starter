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

func TestAcceptAdvisorRejectsStalePathKeys(t *testing.T) {
	apiApp, profileID := testAdvisorAPI(t)
	ctx := context.Background()
	_, res, err := apiApp.Service.PlanForProfile(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	keys := KeysFromSteps(res.Path)
	if len(keys) < 2 {
		t.Skip("need path")
	}
	move := keys[0].GraphID
	after := keys[1].GraphID
	if move == 0 || after == 0 {
		t.Skip("need graph skills")
	}
	if _, err := learning.ApplyReorderProposal(apiApp.Service.Prereqs, keys, move, after); err != nil {
		t.Skip(err)
	}

	stale := append([]string(nil), learning.PathKeyStrings(keys)...)
	stale[0], stale[len(stale)-1] = stale[len(stale)-1], stale[0]

	payload, _ := json.Marshal(advisor.ProposalPayload{
		BridgeNotes: "test",
		Proposals: []advisor.Proposal{
			{Type: "reorder", GraphID: move, AfterGraph: after, Rationale: "demo"},
		},
		PathKeys: stale,
	})
	propID, err := apiApp.Service.Store.SaveProposal(ctx, profileID, payload)
	if err != nil {
		t.Fatal(err)
	}
	err = apiApp.AcceptAdvisor(ctx, profileID, propID)
	if err == nil {
		t.Fatal("expected stale path error")
	}
	if err.Error() != errPathStale {
		t.Fatalf("got %q want %q", err.Error(), errPathStale)
	}
}

func TestUserFacingOrderViolationUsesNames(t *testing.T) {
	tax, err := learning.LoadTaxonomy()
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{Taxonomy: tax}
	msg := svc.UserFacingPlanError(&learning.OrderViolationError{Before: 233, After: 52})
	if msg != "Git must come before Golang" {
		t.Fatalf("got %q", msg)
	}
}

func TestRequestAdviceNoLegalMovesPayload(t *testing.T) {
	tax, err := learning.LoadTaxonomy()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := learning.NewPrerequisiteGraph(nil)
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
	svc := &Service{
		Store:    st,
		Taxonomy: tax,
		Prereqs:  pg,
		Advisor:  &advisor.StaticAdvisor{},
	}
	payload, err := svc.RequestAdvice(context.Background(), id, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(payload.Proposals) != 0 {
		t.Fatalf("expected no proposals when no legal moves, got %+v", payload.Proposals)
	}
	if payload.BridgeNotes != bridgeNoLegalMoves {
		t.Fatalf("bridge %q", payload.BridgeNotes)
	}
	dash, err := svc.LoadProfileState(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if dash.PendingProposal != nil {
		t.Fatal("info-only advice must not create a pending proposal row")
	}
}
