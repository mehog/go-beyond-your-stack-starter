package advisor

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func lessonServer(body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
}

func TestHTTPLessonGeneratorParses(t *testing.T) {
	srv := lessonServer(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"lessons\":[{\"title\":\"T\",\"summary\":\"S\",\"bodyMarkdown\":\"B\",\"estMinutes\":10}]}"}}]}`)
	defer srv.Close()
	g := NewHTTPLessonGenerator(HTTPConfig{BaseURL: srv.URL, APIKey: "k", Model: "m", Timeout: 2 * time.Second})
	got, err := g.Generate(context.Background(), LessonRequest{Skill: "Go"})
	if err != nil || len(got) != 1 || got[0].Title != "T" || got[0].EstMinutes != 10 {
		t.Fatalf("got %+v %v", got, err)
	}
}

func TestHTTPLessonGeneratorTruncated(t *testing.T) {
	srv := lessonServer(`{"choices":[{"finish_reason":"length","message":{"content":"{\"lessons\":["}}]}`)
	defer srv.Close()
	g := NewHTTPLessonGenerator(HTTPConfig{BaseURL: srv.URL, APIKey: "k", Model: "m", Timeout: 2 * time.Second})
	if _, err := g.Generate(context.Background(), LessonRequest{Skill: "Go"}); !errors.Is(err, ErrBadResponse) {
		t.Fatalf("want ErrBadResponse, got %v", err)
	}
}
