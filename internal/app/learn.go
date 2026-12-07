package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

var (
	// ErrStepNotOnPath means the skill key is not a step on the profile's current path.
	ErrStepNotOnPath = errors.New("this skill is not on your learning path")
	// ErrLessonsUnavailable means the lesson generator is not configured.
	ErrLessonsUnavailable = errors.New("lesson generation is not configured")
	// ErrLessonsInvalid means the model output failed validation; nothing was saved.
	ErrLessonsInvalid = errors.New("generated lessons were invalid")
)

const (
	lessonsMin          = 2
	lessonsMax          = 8
	lessonTitleMax      = 120
	lessonBodyMinRunes  = 200
	lessonBodyMaxRunes  = 12000
	lessonGenStaleAfter = 180 // seconds before a stuck "generating" set may be retried
)

type LessonDTO struct {
	ID         int64  `json:"id"`
	Ordinal    int    `json:"ordinal"`
	Title      string `json:"title"`
	Summary    string `json:"summary"`
	BodyMD     string `json:"bodyMarkdown"`
	EstMinutes int    `json:"estMinutes"`
}

type LessonSetDTO struct {
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
	Model     string `json:"model,omitempty"`
	UpdatedAt string `json:"updatedAt"`
}

type LearnDTO struct {
	Step      PathStepDTO   `json:"step"`
	GoalText  string        `json:"goalText"`
	LessonSet *LessonSetDTO `json:"lessonSet"`
	Lessons   []LessonDTO   `json:"lessons"`
}

// LessonGeneratorFromEnv builds the chat-completions lesson generator from LLM_* settings.
func LessonGeneratorFromEnv() advisor.LessonGenerator {
	return advisor.NewHTTPLessonGenerator(advisor.HTTPConfig{
		BaseURL: envDefault("LLM_BASE_URL", "https://api.openai.com/v1"),
		APIKey:  os.Getenv("LLM_API_KEY"),
		Model:   envDefault("LLM_MODEL", "gpt-4o-mini"),
	})
}

// requireAIFeatures gates learning features: flag on and profile uses an AI graph.
func (a *API) requireAIFeatures(ctx context.Context, profileID int64) error {
	if !AIPoweredGraph() || !a.profileUsesAIGraph(ctx, profileID) {
		return ErrGraphFeatureDisabled
	}
	return nil
}

func (a *API) findPathStep(ctx context.Context, profileID int64, skillKey string) (PathStepDTO, string, error) {
	d, err := a.LoadDashboard(ctx, profileID)
	if err != nil {
		return PathStepDTO{}, "", err
	}
	for _, s := range d.Path {
		if s.SkillKey == skillKey {
			return s, d.Profile.GoalText, nil
		}
	}
	return PathStepDTO{}, "", ErrStepNotOnPath
}

// GetLearn returns the path step and any stored lessons for it.
func (a *API) GetLearn(ctx context.Context, profileID int64, skillKey string) (LearnDTO, error) {
	if err := a.requireAIFeatures(ctx, profileID); err != nil {
		return LearnDTO{}, err
	}
	step, goal, err := a.findPathStep(ctx, profileID, skillKey)
	if err != nil {
		return LearnDTO{}, err
	}
	out := LearnDTO{Step: step, GoalText: goal, Lessons: []LessonDTO{}}
	ls, lessons, ok, err := a.Service.Store.LoadLessonSet(ctx, profileID, skillKey)
	if err != nil {
		return LearnDTO{}, err
	}
	if ok {
		out.LessonSet = &LessonSetDTO{Status: ls.Status, Error: ls.Error, Model: ls.Model, UpdatedAt: ls.UpdatedAt}
		for _, l := range lessons {
			out.Lessons = append(out.Lessons, LessonDTO{
				ID: l.ID, Ordinal: l.Ordinal, Title: l.Title, Summary: l.Summary, BodyMD: l.BodyMD, EstMinutes: l.EstMinutes,
			})
		}
	}
	return out, nil
}

// GenerateLessons calls the LLM for the step and stores the lessons atomically.
func (a *API) GenerateLessons(ctx context.Context, profileID int64, skillKey string, replace bool) (LearnDTO, error) {
	if err := a.requireAIFeatures(ctx, profileID); err != nil {
		return LearnDTO{}, err
	}
	if a.LessonGen == nil {
		return LearnDTO{}, ErrLessonsUnavailable
	}
	step, _, err := a.findPathStep(ctx, profileID, skillKey)
	if err != nil {
		return LearnDTO{}, err
	}
	st, err := a.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		return LearnDTO{}, err
	}
	if err := a.Service.Store.BeginLessonGeneration(ctx, profileID, skillKey, replace, lessonGenStaleAfter); err != nil {
		return LearnDTO{}, err
	}
	// Record the outcome even if the client disconnects mid-generation.
	bg := context.WithoutCancel(ctx)
	drafts, err := a.LessonGen.Generate(ctx, advisor.LessonRequest{
		Skill:         step.Name,
		CurrentLevel:  step.CurrentLevel,
		TargetLevel:   step.TargetLevel,
		GoalType:      st.Profile.GoalType,
		GoalText:      st.Profile.GoalText,
		Task:          step.Task,
		Prerequisites: step.Prerequisites,
	})
	if err == nil {
		var lessons []store.Lesson
		lessons, err = validateLessonDrafts(drafts)
		if err == nil {
			err = a.Service.Store.SaveLessons(bg, profileID, skillKey, a.LessonGen.Model(), advisor.LessonPromptVersion, lessons)
		}
	}
	if err != nil {
		log.Printf("generate lessons profile=%d skill=%s: %v", profileID, skillKey, err)
		_ = a.Service.Store.FailLessonGeneration(bg, profileID, skillKey, lessonErrMessage(err))
		return LearnDTO{}, err
	}
	return a.GetLearn(bg, profileID, skillKey)
}

func lessonErrMessage(err error) string {
	switch {
	case errors.Is(err, ErrLessonsInvalid), errors.Is(err, advisor.ErrBadResponse):
		return "The generated lessons were not usable. Please try again."
	case errors.Is(err, advisor.ErrTimeout):
		return "Lesson generation timed out. Please try again."
	default:
		return "Lesson generation failed. Please try again."
	}
}

func validateLessonDrafts(drafts []advisor.LessonDraft) ([]store.Lesson, error) {
	if len(drafts) < lessonsMin || len(drafts) > lessonsMax {
		return nil, fmt.Errorf("%w: got %d lessons", ErrLessonsInvalid, len(drafts))
	}
	out := make([]store.Lesson, 0, len(drafts))
	for i, d := range drafts {
		title := strings.TrimSpace(d.Title)
		body := strings.TrimSpace(d.BodyMarkdown)
		if title == "" || utf8.RuneCountInString(title) > lessonTitleMax {
			return nil, fmt.Errorf("%w: lesson %d title", ErrLessonsInvalid, i+1)
		}
		n := utf8.RuneCountInString(body)
		if n < lessonBodyMinRunes || n > lessonBodyMaxRunes {
			return nil, fmt.Errorf("%w: lesson %d body length %d", ErrLessonsInvalid, i+1, n)
		}
		if strings.Contains(strings.ToLower(body), "<script") {
			return nil, fmt.Errorf("%w: lesson %d contains script", ErrLessonsInvalid, i+1)
		}
		mins := d.EstMinutes
		if mins < 5 {
			mins = 5
		}
		if mins > 60 {
			mins = 60
		}
		out = append(out, store.Lesson{
			Title:      title,
			Summary:    strings.TrimSpace(d.Summary),
			BodyMD:     body,
			EstMinutes: mins,
		})
	}
	return out, nil
}
