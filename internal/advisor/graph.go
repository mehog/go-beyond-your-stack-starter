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

var ErrGraphLLMNotConfigured = errors.New("graph suggest: LLM not configured")

const graphSystemPrompt = `You design learning skill graphs for developers. Respond with JSON only:
{"skills":[{"name":"string","targetLevel":"learning|working|strong"}],"prerequisites":[{"before":"string","after":"string"}],"suggestions":["string"]}
Rules:
- skills: 4-8 skills required to reach the user's goal (use clear skill names, not categories)
- prerequisites: hard learning order edges; before and after must exactly match names in skills
- suggestions: subset of skill names the user might already know (for onboarding chips); use only names from skills
- No markdown; JSON object only`

// GraphDraft is raw LLM output for a per-profile skill graph.
type GraphDraft struct {
	Skills []struct {
		Name        string `json:"name"`
		TargetLevel string `json:"targetLevel"`
	} `json:"skills"`
	Prerequisites []struct {
		Before string `json:"before"`
		After  string `json:"after"`
	} `json:"prerequisites"`
	Suggestions []string `json:"suggestions"`
}

// GraphSuggester calls an OpenAI-compatible API for skill graph drafts.
type GraphSuggester struct {
	client http.Client
	cfg    HTTPConfig
}

func NewGraphSuggester(cfg HTTPConfig) *GraphSuggester {
	if cfg.Timeout == 0 {
		cfg.Timeout = 18 * time.Second
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 1200
	}
	return &GraphSuggester{
		client: http.Client{Timeout: cfg.Timeout},
		cfg:    cfg,
	}
}

func (g *GraphSuggester) Suggest(ctx context.Context, goalType, goalText string) (GraphDraft, error) {
	if strings.TrimSpace(g.cfg.APIKey) == "" {
		return GraphDraft{}, ErrGraphLLMNotConfigured
	}
	prompt := fmt.Sprintf("Goal type: %s\nGoal: %s\n", goalType, goalText)
	body := map[string]any{
		"model": g.cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": graphSystemPrompt},
			{"role": "user", "content": prompt},
		},
		"max_tokens":      g.cfg.MaxTokens,
		"response_format": map[string]string{"type": "json_object"},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return GraphDraft{}, err
	}
	url := strings.TrimRight(g.cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return GraphDraft{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+g.cfg.APIKey)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return GraphDraft{}, fmt.Errorf("%w: %v", ErrTimeout, err)
		}
		return GraphDraft{}, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return GraphDraft{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return GraphDraft{}, fmt.Errorf("%w: status %d", ErrHTTP, resp.StatusCode)
	}
	return parseGraphDraft(data)
}

func parseGraphDraft(data []byte) (GraphDraft, error) {
	var outer chatCompletion
	if err := json.Unmarshal(data, &outer); err != nil {
		return GraphDraft{}, fmt.Errorf("%w: %v", ErrBadResponse, err)
	}
	if len(outer.Choices) == 0 {
		return GraphDraft{}, fmt.Errorf("%w: empty choices", ErrBadResponse)
	}
	content := strings.TrimSpace(outer.Choices[0].Message.Content)
	if content == "" {
		return GraphDraft{}, fmt.Errorf("%w: empty content", ErrBadResponse)
	}
	var draft GraphDraft
	dec := json.NewDecoder(strings.NewReader(content))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&draft); err != nil {
		return GraphDraft{}, fmt.Errorf("%w: %v", ErrBadResponse, err)
	}
	return draft, nil
}
