package web

import (
	"fmt"
	"net/http"
	"strings"
)

func (s *Server) handleExportMarkdown(w http.ResponseWriter, r *http.Request) {
	_, res, err := s.Service.PlanForProfile(r.Context(), s.ProfileID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Learning path\n\n")
	fmt.Fprintf(&b, "**Remaining:** %d minutes\n\n", res.RemainingMins)
	for i, step := range res.Path {
		mark := " "
		if step.Completed {
			mark = "x"
		}
		fmt.Fprintf(&b, "%d. [%s] %s (%d min)\n", i+1, mark, step.Name, step.Minutes)
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}
