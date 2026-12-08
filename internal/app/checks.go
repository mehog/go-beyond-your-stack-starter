package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

const checkGenAttempts = 2

var (
	ErrChecksUnavailable = errors.New("knowledge checks are not configured")
	ErrInvalidCheckKind  = errors.New("kind must be quiz or flashcards")
	ErrInvalidScore      = errors.New("score must be between 0 and total, and total between 1 and 100")
)

type KnowledgeCheckSummaryDTO struct {
	ID        int64  `json:"id"`
	LessonID  int64  `json:"lessonId"`
	Kind      string `json:"kind"`
	CreatedAt string `json:"createdAt"`
	Attempts  int    `json:"attempts"`
	LastScore *int   `json:"lastScore,omitempty"`
	LastTotal *int   `json:"lastTotal,omitempty"`
	BestScore *int   `json:"bestScore,omitempty"`
}

type KnowledgeCheckDTO struct {
	KnowledgeCheckSummaryDTO
	HTML string `json:"html"`
}

type CheckAttemptInput struct {
	Score int `json:"score"`
	Total int `json:"total"`
}

// CheckGeneratorFromEnv builds the chat-completions check generator from LLM_* settings.
func CheckGeneratorFromEnv() advisor.CheckGenerator {
	return advisor.NewHTTPCheckGenerator(advisor.HTTPConfig{
		BaseURL: envDefault("LLM_BASE_URL", "https://api.openai.com/v1"),
		APIKey:  os.Getenv("LLM_API_KEY"),
		Model:   envDefault("LLM_MODEL", "gpt-4o-mini"),
	})
}

func checkSummary(c store.KnowledgeCheck) KnowledgeCheckSummaryDTO {
	return KnowledgeCheckSummaryDTO{
		ID: c.ID, LessonID: c.LessonID, Kind: c.Kind, CreatedAt: c.CreatedAt,
		Attempts: c.Attempts, LastScore: c.LastScore, LastTotal: c.LastTotal, BestScore: c.BestScore,
	}
}

// ListKnowledgeChecks returns summaries (no HTML) for a lesson the profile owns.
func (a *API) ListKnowledgeChecks(ctx context.Context, profileID, lessonID int64) ([]KnowledgeCheckSummaryDTO, error) {
	if err := a.requireAIFeatures(ctx, profileID); err != nil {
		return nil, err
	}
	if _, err := a.Service.Store.LoadOwnedLesson(ctx, profileID, lessonID); err != nil {
		return nil, err
	}
	rows, err := a.Service.Store.ListKnowledgeChecks(ctx, profileID, lessonID)
	if err != nil {
		return nil, err
	}
	out := make([]KnowledgeCheckSummaryDTO, 0, len(rows))
	for _, c := range rows {
		out = append(out, checkSummary(c))
	}
	return out, nil
}

// GetKnowledgeCheck returns one check with its HTML.
func (a *API) GetKnowledgeCheck(ctx context.Context, profileID, checkID int64) (KnowledgeCheckDTO, error) {
	if err := a.requireAIFeatures(ctx, profileID); err != nil {
		return KnowledgeCheckDTO{}, err
	}
	c, err := a.Service.Store.LoadKnowledgeCheck(ctx, profileID, checkID)
	if err != nil {
		return KnowledgeCheckDTO{}, err
	}
	return KnowledgeCheckDTO{KnowledgeCheckSummaryDTO: checkSummary(c), HTML: c.HTML}, nil
}

// CreateKnowledgeCheck generates a quiz or flashcards widget for a lesson.
// The HTML is validated and given a strict CSP before it is stored; rejected output is never saved.
func (a *API) CreateKnowledgeCheck(ctx context.Context, profileID, lessonID int64, kind string) (KnowledgeCheckDTO, error) {
	if err := a.requireAIFeatures(ctx, profileID); err != nil {
		return KnowledgeCheckDTO{}, err
	}
	if kind != "quiz" && kind != "flashcards" {
		return KnowledgeCheckDTO{}, ErrInvalidCheckKind
	}
	if a.CheckGen == nil {
		return KnowledgeCheckDTO{}, ErrChecksUnavailable
	}
	lesson, err := a.Service.Store.LoadOwnedLesson(ctx, profileID, lessonID)
	if err != nil {
		return KnowledgeCheckDTO{}, err
	}
	skill := lesson.SkillKey
	if step, _, err := a.findPathStep(ctx, profileID, lesson.SkillKey); err == nil {
		skill = step.Name
	}
	req := advisor.CheckRequest{Kind: kind, Skill: skill, LessonTitle: lesson.Title, LessonBody: lesson.BodyMD}
	var html string
	// One retry: models sometimes break a sandbox rule; the reason is fed back.
	for attempt := 1; attempt <= checkGenAttempts; attempt++ {
		var raw string
		raw, err = a.CheckGen.GenerateCheck(ctx, req)
		if err == nil {
			html, err = SanitizeCheckHTML(raw)
		}
		if err == nil {
			break
		}
		log.Printf("knowledge check profile=%d lesson=%d attempt=%d: %v", profileID, lessonID, attempt, err)
		if !errors.Is(err, ErrCheckHTMLRejected) {
			return KnowledgeCheckDTO{}, err
		}
		req.Feedback = strings.TrimPrefix(err.Error(), ErrCheckHTMLRejected.Error()+": ")
	}
	if err != nil {
		return KnowledgeCheckDTO{}, err
	}
	sum := sha256.Sum256([]byte(html))
	bg := context.WithoutCancel(ctx)
	id, err := a.Service.Store.CreateKnowledgeCheck(bg, profileID, store.KnowledgeCheck{
		LessonID:      lessonID,
		Kind:          kind,
		HTML:          html,
		HTMLSHA256:    hex.EncodeToString(sum[:]),
		Model:         a.CheckGen.Model(),
		PromptVersion: advisor.CheckPromptVersion,
	})
	if err != nil {
		return KnowledgeCheckDTO{}, err
	}
	return a.GetKnowledgeCheck(bg, profileID, id)
}

// RecordCheckAttempt stores a score reported by the check widget.
func (a *API) RecordCheckAttempt(ctx context.Context, profileID, checkID int64, in CheckAttemptInput) (KnowledgeCheckSummaryDTO, error) {
	if err := a.requireAIFeatures(ctx, profileID); err != nil {
		return KnowledgeCheckSummaryDTO{}, err
	}
	if in.Total < 1 || in.Total > 100 || in.Score < 0 || in.Score > in.Total {
		return KnowledgeCheckSummaryDTO{}, ErrInvalidScore
	}
	if err := a.Service.Store.AddKnowledgeCheckAttempt(ctx, profileID, checkID, in.Score, in.Total); err != nil {
		return KnowledgeCheckSummaryDTO{}, err
	}
	c, err := a.Service.Store.LoadKnowledgeCheck(ctx, profileID, checkID)
	if err != nil {
		return KnowledgeCheckSummaryDTO{}, err
	}
	return checkSummary(c), nil
}
