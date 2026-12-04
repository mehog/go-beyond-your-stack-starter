package advisor

import (
	"context"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

type Request struct {
	ProfileSummary string
	GoalText       string
	Path           []learning.PathStep
	Gap            []learning.PathStep
}

type Advisor interface {
	Advise(ctx context.Context, req Request) (ProposalPayload, error)
}
