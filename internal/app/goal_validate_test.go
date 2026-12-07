package app

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

// fakeDecider returns fixed answers and counts calls.
type fakeDecider struct {
	answers []advisor.DecisionAnswer
	err     error
	calls   int
}

func (f *fakeDecider) Model() string { return "fake" }

func (f *fakeDecider) Decide(context.Context, string, []advisor.DecisionQuestion) ([]advisor.DecisionAnswer, error) {
	f.calls++
	return f.answers, f.err
}

func probs(kv map[string]float64) []advisor.DecisionProbability {
	var out []advisor.DecisionProbability
	for k, v := range kv {
		raw, _ := json.Marshal(k)
		out = append(out, advisor.DecisionProbability{Value: raw, Probability: v})
	}
	return out
}

func answers(learn float64, choice string, conf float64, p map[string]float64, spec float64) []advisor.DecisionAnswer {
	return []advisor.DecisionAnswer{
		{Type: "predicate", Name: "is_learning_goal", Probability: learn},
		{Type: "choice", Name: "goal_type", Choice: choice, Confidence: conf, Probabilities: probs(p)},
		{Type: "score", Name: "specificity", Score: spec},
	}
}

func goalTestAPI(t *testing.T, d advisor.Decider) *API {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return &API{Service: &Service{Store: st}, Decider: d}
}

func TestGoalRuleCheck(t *testing.T) {
	cases := map[string]string{
		"short":                                 "too_short",
		"asdfghjkl qwrtzp":                      "gibberish",
		"aaaaaaaaaaaaaa bbbb":                   "repeated_chars",
		"12345 67890 !!!! ????":                 "not_words",
		"learn go at https://go.dev please":     "contains_url",
		"build <script>alert(1)</script> thing": "contains_code",
	}
	for in, reason := range cases {
		res, failed := goalRuleCheck(in)
		if !failed || res.Reason != reason {
			t.Errorf("%q: got failed=%v reason=%q, want %q", in, failed, res.Reason, reason)
		}
	}
	for _, ok := range []string{
		"Ship a Go HTTP API for my side project",
		"Become a backend engineer working with Kubernetes",
		"Learn Rust and its strengths for systems programming",
	} {
		if res, failed := goalRuleCheck(ok); failed {
			t.Errorf("%q rejected: %+v", ok, res)
		}
	}
}

func TestInterpretGoalAnswers(t *testing.T) {
	tests := []struct {
		name      string
		picked    string
		ans       []advisor.DecisionAnswer
		status    string
		valid     bool
		suggested string
	}{
		{"ok", "project", answers(0.95, "project", 0.9, map[string]float64{"project": 0.9}, 1.6), GoalStatusOK, true, ""},
		{"vague", "project", answers(0.9, "project", 0.7, map[string]float64{"project": 0.7}, 0.2), GoalStatusVague, true, ""},
		{"not learning", "project", answers(0.1, "project", 0.9, nil, 1), GoalStatusRejected, false, ""},
		{"other", "role", answers(0.8, "other", 0.6, map[string]float64{"other": 0.6}, 1), GoalStatusRejected, false, ""},
		{"other prob high", "role", answers(0.8, "role", 0.5, map[string]float64{"role": 0.5, "other": 0.45}, 1), GoalStatusRejected, false, ""},
		{"mismatch", "role", answers(0.9, "new_stack", 0.9, map[string]float64{"new_stack": 0.9, "role": 0.05}, 1), GoalStatusMismatch, false, "new_stack"},
		{"weak mismatch accepted", "role", answers(0.9, "new_stack", 0.6, map[string]float64{"new_stack": 0.6, "role": 0.35}, 1), GoalStatusOK, true, ""},
		{"refusal", "role", []advisor.DecisionAnswer{{Type: "refusal", Name: "is_learning_goal"}}, GoalStatusRejected, false, ""},
	}
	for _, tc := range tests {
		res := interpretGoalAnswers(tc.picked, tc.ans)
		if res.Status != tc.status || res.Valid != tc.valid || res.SuggestedGoalType != tc.suggested {
			t.Errorf("%s: got %+v", tc.name, res)
		}
	}
}

func TestValidateGoalCachesAndFailsClosed(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "1")
	ctx := context.Background()
	d := &fakeDecider{answers: answers(0.95, "project", 0.9, map[string]float64{"project": 0.9}, 1.5)}
	a := goalTestAPI(t, d)
	in := GoalValidateInput{GoalType: "project", GoalText: "Ship a Go HTTP API for my side project"}
	res, err := a.ValidateGoal(ctx, in)
	if err != nil || !res.Valid || res.Source != "decisions" {
		t.Fatalf("first: %+v %v", res, err)
	}
	in.GoalText = "  ship a go   HTTP api for my side project "
	res, err = a.ValidateGoal(ctx, in)
	if err != nil || !res.Valid || res.Source != "cache" || d.calls != 1 {
		t.Fatalf("cached: %+v %v calls=%d", res, err, d.calls)
	}

	// Rule failures never reach the backend.
	if res, _ := a.ValidateGoal(ctx, GoalValidateInput{GoalType: "project", GoalText: "qwrtzpsdfg hjk"}); res.Valid || d.calls != 1 {
		t.Fatalf("rules should reject without a call: %+v calls=%d", res, d.calls)
	}

	failing := goalTestAPI(t, &fakeDecider{err: advisor.ErrHTTP})
	if _, err := failing.ValidateGoal(ctx, GoalValidateInput{GoalType: "role", GoalText: "Become a staff backend engineer"}); !errors.Is(err, ErrGoalValidationUnavailable) {
		t.Fatalf("want unavailable, got %v", err)
	}
	t.Setenv("DECISIONS_PROVIDER", "openai")
	if _, err := goalTestAPI(t, nil).ValidateGoal(ctx, GoalValidateInput{GoalType: "role", GoalText: "Become a staff backend engineer"}); !errors.Is(err, ErrGoalValidationUnavailable) {
		t.Fatalf("nil decider must fail closed, got %v", err)
	}
}

func TestValidateGoalDisabledWithoutFlag(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "0")
	d := &fakeDecider{}
	_, err := goalTestAPI(t, d).ValidateGoal(context.Background(), GoalValidateInput{GoalType: "role", GoalText: "Become a staff backend engineer"})
	if !errors.Is(err, ErrGraphFeatureDisabled) || d.calls != 0 {
		t.Fatalf("want disabled with no calls, got %v calls=%d", err, d.calls)
	}
}

func TestSuggestGraphRejectsInvalidGoal(t *testing.T) {
	t.Setenv("AI_POWERED_GRAPH", "1")
	a := goalTestAPI(t, &fakeDecider{answers: answers(0.05, "other", 0.9, map[string]float64{"other": 0.9}, 0)})
	_, err := a.SuggestGraph(context.Background(), GraphSuggestInput{GoalType: "project", GoalText: "Bake a chocolate cake for my mom"})
	var rejected *GoalRejectedError
	if !errors.As(err, &rejected) {
		t.Fatalf("want GoalRejectedError, got %v", err)
	}
}

// The Decisions API requires instructions on every question.
func TestGoalQuestionsHaveInstructions(t *testing.T) {
	for _, q := range goalQuestions() {
		if q.Instructions == "" {
			t.Errorf("question %s has no instructions", q.Name)
		}
	}
}
