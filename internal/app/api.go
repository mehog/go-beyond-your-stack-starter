package app

import "github.com/mehog/go-beyond-your-stack/internal/advisor"

// API groups application use-cases for HTTP adapters.
type API struct {
	Service          *Service
	DemoResetEnabled bool
	// AdvisorSimulateV1Base is the OpenAI-compatible root (e.g. http://127.0.0.1:8080/v1) for UI demo 503.
	AdvisorSimulateV1Base string
	// Decider answers typed goal-check questions (OpenAI Decisions). Nil when DECISIONS_PROVIDER=off.
	Decider advisor.Decider
	// LessonGen generates lessons for path steps (AI graph profiles only).
	LessonGen advisor.LessonGenerator
	// CheckGen generates HTML quizzes / flashcards for lessons.
	CheckGen advisor.CheckGenerator
}
