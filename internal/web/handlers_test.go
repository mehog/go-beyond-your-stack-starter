package web

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

func TestDashboardRendersFiveSections(t *testing.T) {
	srv := testServer(t)
	csrf := NewCSRF()
	mux := http.NewServeMux()
	srv.CSRF = csrf
	srv.Mount(mux)
	handler := csrf.Middleware(mux)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	body := rr.Body.String()
	for _, id := range []string{"Skill profile", "Gap analysis", "Learning path", "Progress check", "Agent advisor"} {
		if !strings.Contains(body, id) {
			t.Fatalf("missing section %q", id)
		}
	}
}

func testServer(t *testing.T) *Server {
	t.Helper()
	tax, err := learning.LoadTaxonomy()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := learning.NewPrerequisiteGraph(learning.DefaultPrerequisites())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "app.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	id, err := st.EnsureDemoProfile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	tpl := template.Must(template.New("dashboard.html").ParseFS(Assets, "templates/dashboard.html"))
	return &Server{
		Service: &Service{
			Store:    st,
			Taxonomy: tax,
			Prereqs:  pg,
			Advisor:  &advisor.StaticAdvisor{Out: advisor.ProposalPayload{BridgeNotes: "test"}},
		},
		Templates: tpl,
		ProfileID: id,
	}
}
