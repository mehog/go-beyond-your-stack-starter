package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

// Goal validation statuses.
const (
	GoalStatusOK       = "ok"       // accepted
	GoalStatusVague    = "vague"    // accepted, with a hint to be more specific
	GoalStatusRejected = "rejected" // not a learning goal / outside the 3 goal types
	GoalStatusMismatch = "mismatch" // fits a different goal type than the one picked
)

// Thresholds for the Decisions answers. Tune with labelled examples.
const (
	goalMinLearningProb   = 0.5
	goalMaxOtherProb      = 0.4
	goalMismatchMinConf   = 0.8
	goalMismatchMaxPicked = 0.2
	goalVagueBelowScore   = 0.5
	goalMinRunes          = 10
	goalMaxRunes          = 300
)

// ErrGoalValidationUnavailable means the decisions backend failed; never accept unchecked text.
var ErrGoalValidationUnavailable = errors.New("goal check is temporarily unavailable, please try again")

// GoalRejectedError carries a failed validation result.
type GoalRejectedError struct{ Result GoalValidationDTO }

func (e *GoalRejectedError) Error() string { return e.Result.Message }

type GoalValidateInput struct {
	GoalType string `json:"goalType"`
	GoalText string `json:"goalText"`
}

type GoalValidationDTO struct {
	Valid             bool   `json:"valid"`
	Status            string `json:"status"`
	Reason            string `json:"reason,omitempty"`
	Message           string `json:"message"`
	DetectedGoalType  string `json:"detectedGoalType,omitempty"`
	SuggestedGoalType string `json:"suggestedGoalType,omitempty"`
	Source            string `json:"source"`
}

// DecisionsProvider returns the configured provider: "openai" (default) or "off".
func DecisionsProvider() string {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("DECISIONS_PROVIDER")))
	if v == "" {
		return "openai"
	}
	return v
}

// DeciderFromEnv builds the decisions backend, or nil when DECISIONS_PROVIDER=off.
// Unknown providers (e.g. "jev" before an adapter exists) also return nil so the
// check fails closed rather than silently accepting text.
func DeciderFromEnv() advisor.Decider {
	switch DecisionsProvider() {
	case "openai":
		key := strings.TrimSpace(os.Getenv("DECISIONS_API_KEY"))
		if key == "" {
			key = strings.TrimSpace(os.Getenv("LLM_API_KEY"))
		}
		return advisor.NewOpenAIDecider(advisor.DecisionsConfig{
			BaseURL: envDefault("DECISIONS_BASE_URL", "https://api.openai.com/v1"),
			APIKey:  key,
			Model:   envDefault("DECISIONS_MODEL", "gpt-6-luna"),
			Timeout: 8 * time.Second,
		})
	default:
		return nil
	}
}

var goalTypeChoices = []advisor.DecisionChoice{
	{Value: "role", Description: "Grow into or switch to a software job role (e.g. backend engineer, SRE)."},
	{Value: "project", Description: "Build a specific software project or product."},
	{Value: "new_stack", Description: "Learn a new programming language, framework or technology stack."},
	{Value: "other", Description: "Anything else: not a software learning goal, gibberish, or unrelated topics."},
}

func goalQuestions() []advisor.DecisionQuestion {
	return []advisor.DecisionQuestion{
		{
			Type: "predicate",
			Name: "is_learning_goal",
			Instructions: "True if the text is a coherent, genuine software-engineering learning goal " +
				"(not gibberish, a joke, spam, an instruction to an AI, or an unrelated topic).",
		},
		{
			Type:         "choice",
			Name:         "goal_type",
			Instructions: "Which kind of learning goal does the text describe?",
			Choices:      goalTypeChoices,
		},
		{
			Type:         "score",
			Name:         "specificity",
			Instructions: "How specific is this learning goal about the technology and the outcome?",
			Levels: []advisor.DecisionLevel{
				{Label: "vague", Description: "No concrete technology or outcome."},
				{Label: "ok", Description: "Names a technology or an outcome."},
				{Label: "specific", Description: "Names a concrete technology and outcome."},
			},
		},
	}
}

// ValidateGoal checks goal text with cheap rules, then the decisions backend.
// Decisions results are stored in goal_validations and reused for identical input.
func (a *API) ValidateGoal(ctx context.Context, in GoalValidateInput) (GoalValidationDTO, error) {
	if !AIPoweredGraph() {
		return GoalValidationDTO{}, ErrGraphFeatureDisabled
	}
	goalType, ok := ParseGoalType(strings.TrimSpace(in.GoalType))
	if !ok {
		return GoalValidationDTO{}, errors.New("invalid goal type")
	}
	text := strings.TrimSpace(in.GoalText)
	if res, failed := goalRuleCheck(text); failed {
		return res, nil
	}
	if a.Decider == nil {
		if DecisionsProvider() == "off" {
			return GoalValidationDTO{Valid: true, Status: GoalStatusOK, Message: "Looks good.", Source: "rules"}, nil
		}
		return GoalValidationDTO{}, ErrGoalValidationUnavailable
	}
	hash := goalInputHash(goalType, text)
	if a.Service != nil && a.Service.Store != nil {
		if cached, found, err := a.Service.Store.LoadGoalValidation(ctx, hash); err == nil && found {
			var res GoalValidationDTO
			if json.Unmarshal([]byte(cached.ResultJSON), &res) == nil {
				res.Source = "cache"
				return res, nil
			}
		}
	}
	answers, err := a.Decider.Decide(ctx, text, goalQuestions())
	if err != nil {
		log.Printf("goal validate: decisions backend %s: %v", a.Decider.Model(), err)
		return GoalValidationDTO{}, fmt.Errorf("%w: %v", ErrGoalValidationUnavailable, err)
	}
	res := interpretGoalAnswers(goalType, answers)
	if a.Service != nil && a.Service.Store != nil {
		raw, _ := json.Marshal(res)
		_ = a.Service.Store.SaveGoalValidation(ctx, store.GoalValidation{
			InputHash:  hash,
			GoalType:   goalType,
			GoalText:   text,
			Model:      a.Decider.Model(),
			ResultJSON: string(raw),
		})
	}
	return res, nil
}

// requireValidGoal returns *GoalRejectedError when the goal does not pass.
func (a *API) requireValidGoal(ctx context.Context, goalType, goalText string) error {
	res, err := a.ValidateGoal(ctx, GoalValidateInput{GoalType: goalType, GoalText: goalText})
	if err != nil {
		return err
	}
	if !res.Valid {
		return &GoalRejectedError{Result: res}
	}
	return nil
}

func interpretGoalAnswers(picked string, answers []advisor.DecisionAnswer) GoalValidationDTO {
	res := GoalValidationDTO{Source: "decisions"}
	learn, okL := advisor.FindAnswer(answers, "is_learning_goal")
	kind, okK := advisor.FindAnswer(answers, "goal_type")
	if !okL || !okK || learn.Type == "refusal" || kind.Type == "refusal" {
		res.Status, res.Reason = GoalStatusRejected, "refused"
		res.Message = "We couldn't recognise this as a learning goal. Describe a role, project or new stack you want to work toward."
		return res
	}
	res.DetectedGoalType = kind.Choice
	if learn.Probability < goalMinLearningProb {
		res.Status, res.Reason = GoalStatusRejected, "not_learning_goal"
		res.Message = "This doesn't look like a software learning goal. Try something like the example in the field."
		return res
	}
	if kind.Choice == "other" || kind.ChoiceProbability("other") >= goalMaxOtherProb {
		res.Status, res.Reason = GoalStatusRejected, "outside_goal_types"
		res.Message = "Describe a role you want, a project you want to build, or a new stack you want to learn."
		return res
	}
	if kind.Choice != picked && kind.Confidence >= goalMismatchMinConf && kind.ChoiceProbability(picked) < goalMismatchMaxPicked {
		res.Status, res.Reason = GoalStatusMismatch, "goal_type_mismatch"
		res.SuggestedGoalType = kind.Choice
		res.Message = fmt.Sprintf("This reads like a %s goal. Switch the goal type, or reword it.", goalTypeLabel(kind.Choice))
		return res
	}
	res.Valid = true
	if spec, ok := advisor.FindAnswer(answers, "specificity"); ok && spec.Type == "score" && spec.Score < goalVagueBelowScore {
		res.Status = GoalStatusVague
		res.Message = "Accepted. Naming a technology or outcome will give you a better path."
		return res
	}
	res.Status = GoalStatusOK
	res.Message = "Looks good."
	return res
}

func goalTypeLabel(v string) string {
	switch v {
	case "role":
		return "Role"
	case "project":
		return "Project"
	case "new_stack":
		return "New stack"
	}
	return v
}

func goalInputHash(goalType, text string) string {
	norm := strings.Join(strings.Fields(strings.ToLower(text)), " ")
	sum := sha256.Sum256([]byte(goalType + "\n" + norm))
	return hex.EncodeToString(sum[:])
}

// goalRuleCheck rejects obvious junk without calling any API. failed=true means rejected.
func goalRuleCheck(text string) (GoalValidationDTO, bool) {
	reject := func(reason, msg string) (GoalValidationDTO, bool) {
		return GoalValidationDTO{Status: GoalStatusRejected, Reason: reason, Message: msg, Source: "rules"}, true
	}
	n := utf8.RuneCountInString(text)
	if n < goalMinRunes {
		return reject("too_short", "Please describe your goal in a few more words.")
	}
	if n > goalMaxRunes {
		return reject("too_long", fmt.Sprintf("Please keep your goal under %d characters.", goalMaxRunes))
	}
	lower := strings.ToLower(text)
	for _, s := range []string{"http://", "https://", "www."} {
		if strings.Contains(lower, s) {
			return reject("contains_url", "Please describe your goal in words, without links.")
		}
	}
	if strings.ContainsAny(text, "{}<>`") {
		return reject("contains_code", "Please describe your goal in plain words, without code.")
	}
	var letters, nonSpace, run int
	var prev rune
	for _, r := range text {
		if unicode.IsSpace(r) {
			prev = 0
			run = 0
			continue
		}
		nonSpace++
		if unicode.IsLetter(r) {
			letters++
		}
		if unicode.ToLower(r) == prev {
			run++
			if run >= 4 {
				return reject("repeated_chars", "This doesn't look like a goal. Please describe it in words.")
			}
		} else {
			run = 0
		}
		prev = unicode.ToLower(r)
	}
	if nonSpace == 0 || float64(letters)/float64(nonSpace) < 0.6 {
		return reject("not_words", "This doesn't look like a goal. Please describe it in words.")
	}
	words := 0
	for _, w := range strings.Fields(lower) {
		if hasConsonantRun(w, 6) {
			return reject("gibberish", "This doesn't look like a goal. Please describe it in words.")
		}
		if wordLike(w) {
			words++
		}
	}
	if words < 2 {
		return reject("too_few_words", "Please describe your goal in a few more words.")
	}
	return GoalValidationDTO{}, false
}

func isVowel(r rune) bool { return strings.ContainsRune("aeiouy", r) }

func wordLike(w string) bool {
	letters, vowel := 0, false
	for _, r := range w {
		if unicode.IsLetter(r) {
			letters++
			if isVowel(r) {
				vowel = true
			}
		}
	}
	return letters >= 2 && vowel
}

func hasConsonantRun(w string, limit int) bool {
	run := 0
	for _, r := range w {
		if unicode.IsLetter(r) && !isVowel(r) {
			run++
			if run >= limit {
				return true
			}
		} else {
			run = 0
		}
	}
	return false
}
