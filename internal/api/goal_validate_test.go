package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
)

type stubDecider struct {
	answers []advisor.DecisionAnswer
	err     error
}

func (s stubDecider) Model() string { return "stub" }

func (s stubDecider) Decide(context.Context, string, []advisor.DecisionQuestion) ([]advisor.DecisionAnswer, error) {
	return s.answers, s.err
}

func offTopicAnswers() []advisor.DecisionAnswer {
	return []advisor.DecisionAnswer{
		{Type: "predicate", Name: "is_learning_goal", Probability: 0.05},
		{Type: "choice", Name: "goal_type", Choice: "other", Confidence: 0.9},
	}
}

func TestGoalValidateForbiddenWhenFlagOff(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "0")
	handler, _, _ := testAPI(t)
	rr := postJSON(t, handler, 0, http.MethodPost, "/api/v1/goal/validate", `{"goalType":"project","goalText":"Build a Go API"}`)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
}

func TestGoalValidateReturnsResult(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "1")
	handler, apiApp, _ := testAPI(t)
	apiApp.Decider = stubDecider{answers: offTopicAnswers()}
	rr := postJSON(t, handler, 0, http.MethodPost, "/api/v1/goal/validate", `{"goalType":"project","goalText":"Bake a chocolate cake for my mom"}`)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"valid":false`) {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
}

func TestGoalValidateBackendDown(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "1")
	handler, apiApp, _ := testAPI(t)
	apiApp.Decider = stubDecider{err: advisor.ErrHTTP}
	rr := postJSON(t, handler, 0, http.MethodPost, "/api/v1/goal/validate", `{"goalType":"project","goalText":"Ship a Go HTTP API for my side project"}`)
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
}

func TestGraphSuggestRejectsOffTopicGoal(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "1")
	handler, apiApp, _ := testAPI(t)
	apiApp.Decider = stubDecider{answers: offTopicAnswers()}
	rr := postJSON(t, handler, 0, http.MethodPost, "/api/v1/graph/suggest", `{"goalType":"project","goalText":"Bake a chocolate cake for my mom"}`)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
}

func TestLearnForbiddenForTemplateProfile(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "1")
	handler, _, demoID := testAPI(t)
	rr := getWithProfile(t, handler, demoID, "/api/v1/learn/g:52")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
	gen := postJSON(t, handler, demoID, http.MethodPost, "/api/v1/learn/g:52/lessons/generate", ``)
	if gen.Code != http.StatusForbidden {
		t.Fatalf("generate status %d %s", gen.Code, gen.Body.String())
	}
}
