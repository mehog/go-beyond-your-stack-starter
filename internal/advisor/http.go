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

const maxResponseBytes = 32 << 10

var (
	ErrTimeout     = errors.New("advisor: request timed out")
	ErrHTTP        = errors.New("advisor: upstream error")
	ErrBadResponse = errors.New("advisor: invalid response body")
)

type HTTPConfig struct {
	BaseURL   string
	APIKey    string
	Model     string
	Timeout   time.Duration
	MaxTokens int
}

type HTTPAdvisor struct {
	client http.Client
	cfg    HTTPConfig
}

func NewHTTPAdvisor(cfg HTTPConfig) *HTTPAdvisor {
	if cfg.Timeout == 0 {
		cfg.Timeout = 12 * time.Second
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 400
	}
	return &HTTPAdvisor{
		client: http.Client{Timeout: cfg.Timeout},
		cfg:    cfg,
	}
}

func (h *HTTPAdvisor) Advise(ctx context.Context, req Request) (ProposalPayload, error) {
	prompt := buildPrompt(req)
	body := map[string]any{
		"model": h.cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": prompt},
		},
		"max_tokens":      h.cfg.MaxTokens,
		"response_format": map[string]string{"type": "json_object"},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return ProposalPayload{}, err
	}

	url := strings.TrimRight(h.cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return ProposalPayload{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if h.cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+h.cfg.APIKey)
	}

	resp, err := h.client.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return ProposalPayload{}, fmt.Errorf("%w: %v", ErrTimeout, err)
		}
		return ProposalPayload{}, err
	}
	defer resp.Body.Close()
	limited := io.LimitReader(resp.Body, maxResponseBytes)
	data, err := io.ReadAll(limited)
	if err != nil {
		return ProposalPayload{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ProposalPayload{}, fmt.Errorf("%w: status %d", ErrHTTP, resp.StatusCode)
	}
	return parseChatCompletion(data)
}

const systemPrompt = `You help PHP developers learning Go. Respond with JSON only, matching this schema:
{"bridge_notes":"string","proposals":[{"type":"reorder","graph_id":number,"after_graph_id":number,"rationale":"string"}]}
Choose exactly one reorder from the legal_moves list in the user message (use matching graph_id and after_graph_id). Do not invent other moves.`

func buildPrompt(req Request) string {
	var b strings.Builder
	b.WriteString("Profile:\n")
	b.WriteString(req.ProfileSummary)
	b.WriteString("\nGoal: ")
	b.WriteString(req.GoalText)
	b.WriteString("\nGap skills:\n")
	for _, s := range req.Gap {
		fmt.Fprintf(&b, "- id=%d name=%s current=%s target=%s\n", s.Key.GraphID, s.Name, s.CurrentLevel, s.TargetLevel)
	}
	b.WriteString("Path order:\n")
	for _, s := range req.Path {
		fmt.Fprintf(&b, "- id=%d name=%s minutes=%d done=%v\n", s.Key.GraphID, s.Name, s.Minutes, s.Completed)
	}
	b.WriteString("legal_moves (pick exactly one):\n")
	for _, m := range req.LegalReorders {
		if m.AfterGraphID == 0 {
			fmt.Fprintf(&b, "- move graph_id=%d (%s) to front\n", m.MoveGraphID, m.MoveName)
		} else {
			fmt.Fprintf(&b, "- move graph_id=%d (%s) after graph_id=%d (%s)\n",
				m.MoveGraphID, m.MoveName, m.AfterGraphID, m.AfterName)
		}
	}
	return b.String()
}

type chatCompletion struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func parseChatCompletion(data []byte) (ProposalPayload, error) {
	var outer chatCompletion
	if err := json.Unmarshal(data, &outer); err != nil {
		return ProposalPayload{}, fmt.Errorf("%w: %v", ErrBadResponse, err)
	}
	if len(outer.Choices) == 0 {
		return ProposalPayload{}, fmt.Errorf("%w: empty choices", ErrBadResponse)
	}
	content := strings.TrimSpace(outer.Choices[0].Message.Content)
	if content == "" {
		return ProposalPayload{}, fmt.Errorf("%w: empty content", ErrBadResponse)
	}
	var payload ProposalPayload
	dec := json.NewDecoder(strings.NewReader(content))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&payload); err != nil {
		return ProposalPayload{}, fmt.Errorf("%w: %v", ErrBadResponse, err)
	}
	return payload, nil
}

// SanitizePayload drops unknown graph IDs and invalid proposal types.
func SanitizePayload(payload ProposalPayload, allowed map[int64]struct{}) ProposalPayload {
	out := ProposalPayload{BridgeNotes: payload.BridgeNotes}
	for _, p := range payload.Proposals {
		if p.GraphID == 0 {
			continue
		}
		if _, ok := allowed[p.GraphID]; !ok {
			continue
		}
		switch p.Type {
		case "waive", "reorder":
			out.Proposals = append(out.Proposals, p)
		}
		if len(out.Proposals) >= 2 {
			break
		}
	}
	return out
}
