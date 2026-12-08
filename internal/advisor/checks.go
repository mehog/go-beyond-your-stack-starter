package advisor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// CheckPromptVersion is stored with each knowledge check; bump it when the prompt changes.
const CheckPromptVersion = "checks-v2"

const checkSystemPrompt = `You build small self-contained interactive learning widgets as a single HTML document.
Respond with JSON only: {"html":"<!DOCTYPE html>..."}
Hard rules for the HTML (it runs in a locked-down sandbox; breaking a rule gets it rejected):
- One complete document starting with <!DOCTYPE html>, with all CSS in <style> and all JavaScript in inline <script>
- No external resources of any kind: no src or href to URLs, no <link>, no @import, no fonts, no images except data: URIs, no "http://" or "https://" anywhere
- No network or storage APIs: no fetch, XMLHttpRequest, WebSocket, EventSource, localStorage, sessionStorage, indexedDB, cookies
- A global function gbysReport(score, total) is provided by the host page. You MUST call it exactly once each time
  the learner finishes a run, with integers, e.g. gbysReport(correctCount, questions.length). Do not define it yourself.
- Never use window.top, window.parent, opener or postMessage yourself
- No forms, iframes, window.open or navigation
- Under 40,000 characters. Clean, accessible, light theme, system font stack, works from 320px to 900px wide
- Only test material that appears in the lesson`

const quizInstructions = `Build a QUIZ: 5 to 8 multiple-choice questions (4 options, one correct) about the lesson.
Show one question at a time with a progress indicator. After each answer, reveal whether it was right and a one-sentence explanation, then a Next button.
At the end show the score with a short summary and a "Try again" button that reshuffles; call gbysReport(score, total) once per completed run.`

const flashcardInstructions = `Build FLASHCARDS: 6 to 12 cards, each with a question or term on the front and a concise answer on the back.
Click or press Space to flip. After flipping, the learner marks "I knew it" or "Still learning". Show progress.
At the end show how many were known, offer "Review the ones I missed", and call gbysReport(known, cards.length) once per completed round.`

// CheckRequest is the lesson a knowledge check is built from.
type CheckRequest struct {
	Kind        string // quiz | flashcards
	Skill       string
	LessonTitle string
	LessonBody  string
	// Feedback explains why the previous attempt was rejected (retry only).
	Feedback string
}

// CheckGenerator builds an HTML knowledge check for a lesson.
type CheckGenerator interface {
	GenerateCheck(ctx context.Context, req CheckRequest) (string, error)
	Model() string
}

// HTTPCheckGenerator calls an OpenAI-compatible chat completions API.
type HTTPCheckGenerator struct {
	client http.Client
	cfg    HTTPConfig
}

func NewHTTPCheckGenerator(cfg HTTPConfig) *HTTPCheckGenerator {
	if cfg.Timeout == 0 {
		cfg.Timeout = 100 * time.Second
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 12000
	}
	return &HTTPCheckGenerator{client: http.Client{Timeout: cfg.Timeout}, cfg: cfg}
}

func (g *HTTPCheckGenerator) Model() string { return g.cfg.Model }

func (g *HTTPCheckGenerator) GenerateCheck(ctx context.Context, req CheckRequest) (string, error) {
	if strings.TrimSpace(g.cfg.APIKey) == "" {
		return "", ErrGraphLLMNotConfigured
	}
	instr := quizInstructions
	if req.Kind == "flashcards" {
		instr = flashcardInstructions
	}
	user := fmt.Sprintf("%s\n\nSkill: %s\nLesson title: %s\n\nLesson (Markdown):\n%s", instr, req.Skill, req.LessonTitle, req.LessonBody)
	if req.Feedback != "" {
		user += "\n\nYour previous attempt was rejected because: " + req.Feedback + ". Fix that and follow every rule."
	}
	content, err := chatJSON(ctx, &g.client, g.cfg, checkSystemPrompt, user, maxLessonResponseBytes)
	if err != nil {
		return "", err
	}
	var out struct {
		HTML string `json:"html"`
	}
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		return "", fmt.Errorf("%w: %v", ErrBadResponse, err)
	}
	return out.HTML, nil
}
