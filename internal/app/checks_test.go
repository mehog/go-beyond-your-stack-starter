package app

import (
	"context"
	"errors"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

type fakeCheckGen struct {
	html  string
	err   error
	calls int
	last  advisor.CheckRequest
}

func (f *fakeCheckGen) Model() string { return "fake-checks" }

func (f *fakeCheckGen) GenerateCheck(_ context.Context, req advisor.CheckRequest) (string, error) {
	f.calls++
	f.last = req
	return f.html, f.err
}

func checksTestAPI(t *testing.T) (*API, *fakeCheckGen, int64, int64) {
	t.Helper()
	a, pid, key := learnTestAPI(t, &fakeLessonGen{drafts: goodDrafts(3)})
	out, err := a.GenerateLessons(context.Background(), pid, key, false)
	if err != nil {
		t.Fatal(err)
	}
	gen := &fakeCheckGen{html: goodCheck}
	a.CheckGen = gen
	return a, gen, pid, out.Lessons[0].ID
}

func TestKnowledgeCheckLifecycle(t *testing.T) {
	ctx := context.Background()
	a, gen, pid, lessonID := checksTestAPI(t)
	c, err := a.CreateKnowledgeCheck(ctx, pid, lessonID, "quiz")
	if err != nil {
		t.Fatal(err)
	}
	if c.Kind != "quiz" || c.Attempts != 0 || gen.last.LessonTitle == "" || gen.last.Skill != "Rust ownership" {
		t.Fatalf("unexpected check %+v req %+v", c.KnowledgeCheckSummaryDTO, gen.last)
	}
	if _, err := a.RecordCheckAttempt(ctx, pid, c.ID, CheckAttemptInput{Score: 2, Total: 5}); err != nil {
		t.Fatal(err)
	}
	sum, err := a.RecordCheckAttempt(ctx, pid, c.ID, CheckAttemptInput{Score: 4, Total: 5})
	if err != nil || sum.Attempts != 2 || *sum.LastScore != 4 || *sum.BestScore != 4 {
		t.Fatalf("attempt summary %+v %v", sum, err)
	}
	list, err := a.ListKnowledgeChecks(ctx, pid, lessonID)
	if err != nil || len(list) != 1 || list[0].ID != c.ID {
		t.Fatalf("list %+v %v", list, err)
	}
	for _, bad := range []CheckAttemptInput{{Score: 6, Total: 5}, {Score: -1, Total: 5}, {Score: 0, Total: 0}, {Score: 1, Total: 101}} {
		if _, err := a.RecordCheckAttempt(ctx, pid, c.ID, bad); !errors.Is(err, ErrInvalidScore) {
			t.Errorf("%+v: want ErrInvalidScore, got %v", bad, err)
		}
	}
}

func TestKnowledgeCheckRejectsUnsafeHTMLAndBadInput(t *testing.T) {
	ctx := context.Background()
	a, gen, pid, lessonID := checksTestAPI(t)
	gen.html = `<!DOCTYPE html><html><head></head><body><script>fetch('/api');gbysReport(1,1)</script></body></html>`
	if _, err := a.CreateKnowledgeCheck(ctx, pid, lessonID, "flashcards"); !errors.Is(err, ErrCheckHTMLRejected) {
		t.Fatalf("want rejected, got %v", err)
	}
	if list, _ := a.ListKnowledgeChecks(ctx, pid, lessonID); len(list) != 0 {
		t.Fatalf("rejected HTML must not be stored: %+v", list)
	}
	if _, err := a.CreateKnowledgeCheck(ctx, pid, lessonID, "essay"); !errors.Is(err, ErrInvalidCheckKind) {
		t.Fatalf("want invalid kind, got %v", err)
	}
	if gen.calls != checkGenAttempts {
		t.Fatalf("rejected HTML should be retried once, then invalid kind must not call; calls=%d", gen.calls)
	}
	if gen.last.Feedback != "fetch" {
		t.Fatalf("retry should carry the rejection reason, got %q", gen.last.Feedback)
	}
}

func TestKnowledgeCheckOwnership(t *testing.T) {
	ctx := context.Background()
	a, _, pid, lessonID := checksTestAPI(t)
	c, err := a.CreateKnowledgeCheck(ctx, pid, lessonID, "quiz")
	if err != nil {
		t.Fatal(err)
	}
	other, err := a.Service.Store.RegisterAccount(ctx, "other@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.CommitGraph(ctx, other, GraphCommitInput{Skills: []GraphSkillDTO{{Name: "Go", TargetLevel: "working"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.GetKnowledgeCheck(ctx, other, c.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("other profile read: %v", err)
	}
	if _, err := a.RecordCheckAttempt(ctx, other, c.ID, CheckAttemptInput{Score: 1, Total: 1}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("other profile attempt: %v", err)
	}
	if _, err := a.CreateKnowledgeCheck(ctx, other, lessonID, "quiz"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("other profile create: %v", err)
	}
}
