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

// LessonPromptVersion is stored with each lesson set; bump it when the prompt changes.
const LessonPromptVersion = "lessons-v1"

const maxLessonResponseBytes = 256 << 10

const lessonSystemPrompt = `You write short, practical lessons for software developers. Respond with JSON only:
{"lessons":[{"title":"string","summary":"string","bodyMarkdown":"string","estMinutes":number}]}
Rules:
- 3 to 6 lessons, ordered from first to last, that take the learner from their current level to the target level for the skill
- Build on the listed prerequisites; do not re-teach them
- title: at most 80 characters; summary: one sentence
- bodyMarkdown: 150-450 words of GitHub-flavoured Markdown with headings, short code examples in fenced blocks, and a "Try it" exercise at the end
- No HTML tags, no images, no links
- estMinutes: integer between 5 and 60
- No text outside the JSON object`

// LessonRequest describes the path step to teach.
type LessonRequest struct {
	Skill         string
	CurrentLevel  string
	TargetLevel   string
	GoalType      string
	GoalText      string
	Task          string
	Prerequisites []string
}

// LessonDraft is one generated lesson before validation.
type LessonDraft struct {
	Title        string `json:"title"`
	Summary      string `json:"summary"`
	BodyMarkdown string `json:"bodyMarkdown"`
	EstMinutes   int    `json:"estMinutes"`
}

// LessonGenerator creates lessons for a path step.
type LessonGenerator interface {
	Generate(ctx context.Context, req LessonRequest) ([]LessonDraft, error)
	Model() string
}

// HTTPLessonGenerator calls an OpenAI-compatible chat completions API.
type HTTPLessonGenerator struct {
	client http.Client
	cfg    HTTPConfig
}

func NewHTTPLessonGenerator(cfg HTTPConfig) *HTTPLessonGenerator {
	if cfg.Timeout == 0 {
		cfg.Timeout = 90 * time.Second
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 6000
	}
	return &HTTPLessonGenerator{client: http.Client{Timeout: cfg.Timeout}, cfg: cfg}
}

func (g *HTTPLessonGenerator) Model() string { return g.cfg.Model }

func (g *HTTPLessonGenerator) Generate(ctx context.Context, req LessonRequest) ([]LessonDraft, error) {
	if strings.TrimSpace(g.cfg.APIKey) == "" {
		return nil, ErrGraphLLMNotConfigured
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Skill: %s\nCurrent level: %s\nTarget level: %s\n", req.Skill, req.CurrentLevel, req.TargetLevel)
	fmt.Fprintf(&b, "Learner goal (%s): %s\n", req.GoalType, req.GoalText)
	if req.Task != "" {
		fmt.Fprintf(&b, "Practice task for this step: %s\n", req.Task)
	}
	if len(req.Prerequisites) > 0 {
		fmt.Fprintf(&b, "Already covered prerequisites: %s\n", strings.Join(req.Prerequisites, ", "))
	}
	content, err := chatJSON(ctx, &g.client, g.cfg, lessonSystemPrompt, b.String(), maxLessonResponseBytes)
	if err != nil {
		return nil, err
	}
	var out struct {
		Lessons []LessonDraft `json:"lessons"`
	}
	dec := json.NewDecoder(strings.NewReader(content))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadResponse, err)
	}
	return out.Lessons, nil
}

// chatJSON sends one system+user exchange with JSON output and returns the message content.
func chatJSON(ctx context.Context, client *http.Client, cfg HTTPConfig, system, user string, limit int64) (string, error) {
	raw, err := json.Marshal(map[string]any{
		"model": cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"max_tokens":      cfg.MaxTokens,
		"response_format": map[string]string{"type": "json_object"},
	})
	if err != nil {
		return "", err
	}
	url := strings.TrimRight(cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	resp, err := client.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || isTimeout(err) {
			return "", fmt.Errorf("%w: %v", ErrTimeout, err)
		}
		return "", fmt.Errorf("%w: %v", ErrHTTP, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("%w: status %d: %s", ErrHTTP, resp.StatusCode, strings.TrimSpace(string(data)))
	}
	var outer struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &outer); err != nil {
		return "", fmt.Errorf("%w: %v", ErrBadResponse, err)
	}
	if len(outer.Choices) == 0 {
		return "", fmt.Errorf("%w: empty choices", ErrBadResponse)
	}
	if outer.Choices[0].FinishReason == "length" {
		return "", fmt.Errorf("%w: response truncated", ErrBadResponse)
	}
	content := strings.TrimSpace(outer.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("%w: empty content", ErrBadResponse)
	}
	return content, nil
}
