package app

import (
	"errors"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
)

func AdvisorErrMessage(err error) string {
	switch {
	case errors.Is(err, advisor.ErrHTTP):
		return "Advisor unavailable (upstream error). Your learning path is unchanged."
	case errors.Is(err, advisor.ErrTimeout):
		return "Advisor timed out. Your learning path is unchanged."
	case errors.Is(err, advisor.ErrBadResponse):
		return "Advisor returned invalid data. Your learning path is unchanged."
	default:
		return "Advisor request failed. Your learning path is unchanged."
	}
}
