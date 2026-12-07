package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

type fakeLessonGen struct {
	drafts []advisor.LessonDraft
	err    error
	calls  int
}

func (f *fakeLessonGen) Model() string { return "fake-lessons" }

func (f *fakeLessonGen) Generate(context.Context, advisor.LessonRequest) ([]advisor.LessonDraft, error) {
	f.calls++
	return f.drafts, f.err
}

func goodDrafts(n int) []advisor.LessonDraft {
	var out []advisor.LessonDraft
	for i := 0; i < n; i++ {
		out = append(out, advisor.LessonDraft{
			Title:        "Lesson title",
			Summary:      "One line.",
			BodyMarkdown: "## Heading\n\n" + strings.Repeat("Ownership explained in words. ", 12),
			EstMinutes:   90,
		})
	}
	return out
}

// learnTestAPI returns an API with an AI-graph profile whose path has one custom step.
func learnTestAPI(t *testing.T, gen advisor.LessonGenerator) (*API, int64, string) {
	t.Helper()
	t.Setenv("AI_POWERED_GRAPH", "1")
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tax, _ := learning.LoadTaxonomy()
	pg, _ := learning.NewPrerequisiteGraph(learning.DefaultPrerequisites())
	a := &API{
		Service:   &Service{Store: st, Taxonomy: tax, Prereqs: pg, Advisor: &advisor.StaticAdvisor{}},
		LessonGen: gen,
	}
	pid, err := st.RegisterAccount(ctx, "learn@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.CommitGraph(ctx, pid, GraphCommitInput{
		Skills: []GraphSkillDTO{{Name: "Rust ownership", TargetLevel: "working"}},
	}); err != nil {
		t.Fatal(err)
	}
	d, err := a.LoadDashboard(ctx, pid)
	if err != nil || len(d.Path) == 0 {
		t.Fatalf("expected a path step: %v %+v", err, d.Path)
	}
	return a, pid, d.Path[0].SkillKey
}

func TestGenerateLessonsSavesAndConflicts(t *testing.T) {
	ctx := context.Background()
	gen := &fakeLessonGen{drafts: goodDrafts(3)}
	a, pid, key := learnTestAPI(t, gen)

	before, err := a.GetLearn(ctx, pid, key)
	if err != nil || before.LessonSet != nil || len(before.Lessons) != 0 {
		t.Fatalf("expected empty: %+v %v", before, err)
	}
	out, err := a.GenerateLessons(ctx, pid, key, false)
	if err != nil {
		t.Fatal(err)
	}
	if out.LessonSet == nil || out.LessonSet.Status != store.LessonSetReady || len(out.Lessons) != 3 {
		t.Fatalf("unexpected result %+v", out)
	}
	if out.Lessons[0].EstMinutes != 60 || out.Lessons[2].Ordinal != 3 {
		t.Fatalf("minutes not clamped or ordinals wrong: %+v", out.Lessons)
	}
	if _, err := a.GenerateLessons(ctx, pid, key, false); !errors.Is(err, store.ErrLessonsExist) {
		t.Fatalf("want ErrLessonsExist, got %v", err)
	}
	gen.drafts = goodDrafts(4)
	out, err = a.GenerateLessons(ctx, pid, key, true)
	if err != nil || len(out.Lessons) != 4 {
		t.Fatalf("replace: %v %d", err, len(out.Lessons))
	}
}

func TestGenerateLessonsInvalidKeepsPrevious(t *testing.T) {
	ctx := context.Background()
	gen := &fakeLessonGen{drafts: []advisor.LessonDraft{{Title: "Only one", BodyMarkdown: "short"}}}
	a, pid, key := learnTestAPI(t, gen)
	if _, err := a.GenerateLessons(ctx, pid, key, false); !errors.Is(err, ErrLessonsInvalid) {
		t.Fatalf("want invalid, got %v", err)
	}
	got, _ := a.GetLearn(ctx, pid, key)
	if got.LessonSet == nil || got.LessonSet.Status != store.LessonSetFailed || len(got.Lessons) != 0 {
		t.Fatalf("expected failed set with no lessons: %+v", got)
	}
	// Retry after failure works.
	gen.drafts = goodDrafts(3)
	if _, err := a.GenerateLessons(ctx, pid, key, false); err != nil {
		t.Fatal(err)
	}
	// A failed regenerate keeps the earlier lessons.
	gen.err = advisor.ErrTimeout
	if _, err := a.GenerateLessons(ctx, pid, key, true); !errors.Is(err, advisor.ErrTimeout) {
		t.Fatalf("want timeout, got %v", err)
	}
	got, _ = a.GetLearn(ctx, pid, key)
	if got.LessonSet.Status != store.LessonSetReady || len(got.Lessons) != 3 || got.LessonSet.Error == "" {
		t.Fatalf("expected previous lessons kept with error: %+v", got.LessonSet)
	}
}

func TestLearnGates(t *testing.T) {
	ctx := context.Background()
	a, pid, key := learnTestAPI(t, &fakeLessonGen{drafts: goodDrafts(3)})
	if _, err := a.GetLearn(ctx, pid, "g:999999"); !errors.Is(err, ErrStepNotOnPath) {
		t.Fatalf("want not on path, got %v", err)
	}
	demoID, err := a.Service.Store.ProfileIDForEmail(ctx, store.DemoAccountEmail)
	if err == nil {
		if _, err := a.GetLearn(ctx, demoID, key); !errors.Is(err, ErrGraphFeatureDisabled) {
			t.Fatalf("demo profile should be gated, got %v", err)
		}
	}
	t.Setenv("AI_POWERED_GRAPH", "0")
	if _, err := a.GetLearn(ctx, pid, key); !errors.Is(err, ErrGraphFeatureDisabled) {
		t.Fatalf("want disabled, got %v", err)
	}
	a.LessonGen = nil
	t.Setenv("AI_POWERED_GRAPH", "1")
	if _, err := a.GenerateLessons(ctx, pid, key, false); !errors.Is(err, ErrLessonsUnavailable) {
		t.Fatalf("want unavailable, got %v", err)
	}
}

func TestBeginLessonGenerationInProgress(t *testing.T) {
	ctx := context.Background()
	a, pid, key := learnTestAPI(t, &fakeLessonGen{})
	st := a.Service.Store
	if err := st.BeginLessonGeneration(ctx, pid, key, false, 180); err != nil {
		t.Fatal(err)
	}
	if err := st.BeginLessonGeneration(ctx, pid, key, true, 180); !errors.Is(err, store.ErrLessonsInProgress) {
		t.Fatalf("want in progress, got %v", err)
	}
}
