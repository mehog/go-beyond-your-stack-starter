package advisor

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPAdvisor503(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	a := NewHTTPAdvisor(HTTPConfig{BaseURL: srv.URL, Model: "test", Timeout: 2 * time.Second})
	_, err := a.Advise(context.Background(), Request{GoalText: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrHTTP) {
		t.Fatalf("expected HTTP error, got %v", err)
	}
}

func TestHTTPAdvisorSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"bridge_notes\":\"ok\",\"proposals\":[{\"type\":\"waive\",\"graph_id\":13,\"rationale\":\"skip\"}]}"}}]}`))
	}))
	defer srv.Close()

	a := NewHTTPAdvisor(HTTPConfig{BaseURL: srv.URL, Model: "test", Timeout: 2 * time.Second})
	out, err := a.Advise(context.Background(), Request{GoalText: "go"})
	if err != nil {
		t.Fatal(err)
	}
	if out.BridgeNotes != "ok" || len(out.Proposals) != 1 {
		t.Fatalf("unexpected %+v", out)
	}
}

func TestMalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"not-json"}}]}`))
	}))
	defer srv.Close()
	a := NewHTTPAdvisor(HTTPConfig{BaseURL: srv.URL, Model: "test", Timeout: 2 * time.Second})
	_, err := a.Advise(context.Background(), Request{})
	if err == nil || !strings.Contains(err.Error(), "invalid response") {
		t.Fatalf("expected bad response, got %v", err)
	}
}
