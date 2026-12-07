package advisor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ErrDecisionsNotConfigured means no decisions backend (or API key) is available.
var ErrDecisionsNotConfigured = errors.New("decisions: not configured")

// DecisionChoice is one allowed value for a choice question.
type DecisionChoice struct {
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
}

// DecisionLevel is one ordered level for a score question (low to high).
type DecisionLevel struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

// DecisionQuestion is a typed question: predicate, choice or score.
type DecisionQuestion struct {
	Type         string           `json:"type"`
	Name         string           `json:"name"`
	Instructions string           `json:"instructions,omitempty"`
	Choices      []DecisionChoice `json:"choices,omitempty"`
	Levels       []DecisionLevel  `json:"levels,omitempty"`
}

// DecisionProbability is a per-value probability for choice and score answers.
type DecisionProbability struct {
	Value       json.RawMessage `json:"value"`
	Label       string          `json:"label,omitempty"`
	Probability float64         `json:"probability"`
}

// DecisionAnswer is one typed answer, matched to its question by Name.
// Type "refusal" means the model declined to answer that question.
type DecisionAnswer struct {
	Type          string                `json:"type"`
	Name          string                `json:"name"`
	Probability   float64               `json:"probability,omitempty"`
	Choice        string                `json:"choice,omitempty"`
	Score         float64               `json:"score,omitempty"`
	Confidence    float64               `json:"confidence,omitempty"`
	Probabilities []DecisionProbability `json:"probabilities,omitempty"`
}

// ChoiceProbability returns the probability the model gave to value (0 if absent).
func (a DecisionAnswer) ChoiceProbability(value string) float64 {
	for _, p := range a.Probabilities {
		var s string
		if err := json.Unmarshal(p.Value, &s); err == nil && s == value {
			return p.Probability
		}
	}
	return 0
}

// Decider answers typed questions about an input text.
// Implementations: OpenAIDecider (OpenAI Decisions API); others (e.g. Jev) can be added later.
type Decider interface {
	Decide(ctx context.Context, input string, questions []DecisionQuestion) ([]DecisionAnswer, error)
	// Model identifies the backend/model for audit rows.
	Model() string
}

// DecisionsConfig configures an OpenAI-compatible Decisions endpoint.
type DecisionsConfig struct {
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

// OpenAIDecider calls POST {BaseURL}/decisions.
type OpenAIDecider struct {
	client http.Client
	cfg    DecisionsConfig
}

func NewOpenAIDecider(cfg DecisionsConfig) *OpenAIDecider {
	if cfg.Timeout == 0 {
		cfg.Timeout = 8 * time.Second
	}
	return &OpenAIDecider{client: http.Client{Timeout: cfg.Timeout}, cfg: cfg}
}

func (d *OpenAIDecider) Model() string { return "openai:" + d.cfg.Model }

func (d *OpenAIDecider) Decide(ctx context.Context, input string, questions []DecisionQuestion) ([]DecisionAnswer, error) {
	if strings.TrimSpace(d.cfg.APIKey) == "" {
		return nil, ErrDecisionsNotConfigured
	}
	raw, err := json.Marshal(map[string]any{
		"model":     d.cfg.Model,
		"input":     input,
		"questions": questions,
	})
	if err != nil {
		return nil, err
	}
	url := strings.TrimRight(d.cfg.BaseURL, "/") + "/decisions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+d.cfg.APIKey)
	resp, err := d.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || isTimeout(err) {
			return nil, fmt.Errorf("%w: %v", ErrTimeout, err)
		}
		return nil, fmt.Errorf("%w: %v", ErrHTTP, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: status %d: %s", ErrHTTP, resp.StatusCode, strings.TrimSpace(string(data)))
	}
	var out struct {
		Answers []DecisionAnswer `json:"answers"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadResponse, err)
	}
	if len(out.Answers) == 0 {
		return nil, fmt.Errorf("%w: no answers", ErrBadResponse)
	}
	return out.Answers, nil
}

func isTimeout(err error) bool {
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}

// FindAnswer returns the answer with the given question name.
func FindAnswer(answers []DecisionAnswer, name string) (DecisionAnswer, bool) {
	for _, a := range answers {
		if a.Name == name {
			return a, true
		}
	}
	return DecisionAnswer{}, false
}
