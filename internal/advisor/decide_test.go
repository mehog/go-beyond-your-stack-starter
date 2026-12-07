package advisor

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOpenAIDeciderParsesAnswers(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/decisions" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("unexpected request %s %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"answers":[
			{"type":"predicate","name":"p","probability":0.9},
			{"type":"choice","name":"c","choice":"role","confidence":0.8,
			 "probabilities":[{"value":"role","probability":0.85},{"value":"other","probability":0.05}]}]}`))
	}))
	defer srv.Close()
	d := NewOpenAIDecider(DecisionsConfig{BaseURL: srv.URL, APIKey: "k", Model: "m", Timeout: 2 * time.Second})
	ans, err := d.Decide(context.Background(), "x", []DecisionQuestion{{Type: "predicate", Name: "p"}})
	if err != nil {
		t.Fatal(err)
	}
	if got["model"] != "m" || got["input"] != "x" {
		t.Fatalf("request body %v", got)
	}
	c, ok := FindAnswer(ans, "c")
	if !ok || c.Choice != "role" || c.ChoiceProbability("role") != 0.85 || c.ChoiceProbability("project") != 0 {
		t.Fatalf("choice answer %+v", c)
	}
}

func TestOpenAIDeciderErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	d := NewOpenAIDecider(DecisionsConfig{BaseURL: srv.URL, APIKey: "k", Model: "m"})
	if _, err := d.Decide(context.Background(), "x", nil); !errors.Is(err, ErrHTTP) {
		t.Fatalf("want ErrHTTP, got %v", err)
	}
	noKey := NewOpenAIDecider(DecisionsConfig{BaseURL: srv.URL, Model: "m"})
	if _, err := noKey.Decide(context.Background(), "x", nil); !errors.Is(err, ErrDecisionsNotConfigured) {
		t.Fatalf("want ErrDecisionsNotConfigured, got %v", err)
	}
}
