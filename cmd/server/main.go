package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/api"
	"github.com/mehog/go-beyond-your-stack/internal/app"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

func main() {
	if err := loadDotEnv(".env"); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	addr := env("ADDR", ":8080")
	dbPath := env("DATABASE_PATH", filepath.Join("data", "app.db"))
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		log.Fatal(err)
	}

	tax, err := learning.LoadTaxonomy()
	if err != nil {
		log.Fatal(err)
	}
	pg, err := learning.NewPrerequisiteGraph(learning.DefaultPrerequisites())
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	if _, err := st.EnsureDemoProfile(ctx); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	listenHost, listenPort := splitAddr(addr)
	advisorImpl := buildAdvisor(listenHost, listenPort)

	csrf := api.NewCSRF()
	apiSrv := &api.Server{
		App: &app.API{
			Service: &app.Service{
				Store:    st,
				Taxonomy: tax,
				Prereqs:  pg,
				Advisor:  advisorImpl,
			},
			DemoResetEnabled:      app.DemoResetEnabled(),
			AdvisorSimulateV1Base: "http://" + listenHost + ":" + listenPort + "/v1",
			Decider:               app.DeciderFromEnv(),
			LessonGen:             app.LessonGeneratorFromEnv(),
			CheckGen:              app.CheckGeneratorFromEnv(),
		},
		CSRF: csrf,
	}
	apiSrv.Mount(mux)

	handler := withLimits(api.CORSMiddleware(csrf.Middleware(mux)))
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("API listening on %s (UI: Angular apps/web)", addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

func buildAdvisor(host, port string) advisor.Advisor {
	mode := strings.ToLower(env("ADVISOR_MODE", "static"))
	switch mode {
	case "http":
		return advisor.NewHTTPAdvisor(advisor.HTTPConfig{
			BaseURL: env("LLM_BASE_URL", "https://api.openai.com/v1"),
			APIKey:  os.Getenv("LLM_API_KEY"),
			Model:   env("LLM_MODEL", "gpt-4o-mini"),
		})
	case "demo_fail":
		return advisor.NewHTTPAdvisor(advisor.HTTPConfig{
			BaseURL: "http://" + host + ":" + port + "/v1",
			Model:   "demo",
			Timeout: 3 * time.Second,
		})
	default:
		return &advisor.StaticAdvisor{Out: advisor.ProposalPayload{
			BridgeNotes: "Your Laravel routing and dependency-injection experience maps cleanly to Go interfaces and explicit handlers; focus on explicit error handling and smaller packages first.",
			Proposals: []advisor.Proposal{
				{Type: "waive", GraphID: 13, Rationale: "Container basics transfer from Docker in PHP projects; spend the time on Go modules first."},
			},
		}}
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func splitAddr(addr string) (host, port string) {
	host = "127.0.0.1"
	port = "8080"
	if strings.HasPrefix(addr, ":") {
		port = strings.TrimPrefix(addr, ":")
		return host, port
	}
	if h, p, ok := strings.Cut(addr, ":"); ok {
		if h != "" {
			host = h
		}
		port = p
	}
	return host, port
}

func withLimits(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		next.ServeHTTP(w, r)
	})
}
