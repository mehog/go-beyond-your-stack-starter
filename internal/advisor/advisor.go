package advisor

import (
	"context"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

// LegalReorder is one prerequisite-safe reorder the model may choose.
type LegalReorder struct {
	MoveGraphID  int64
	AfterGraphID int64
	MoveName     string
	AfterName    string
}

type Request struct {
	ProfileSummary string
	GoalText       string
	Path           []learning.PathStep
	Gap            []learning.PathStep
	LegalReorders  []LegalReorder
}

type Advisor interface {
	Advise(ctx context.Context, req Request) (ProposalPayload, error)
}
