package advisor

import (
	"context"
)

// StaticAdvisor returns a fixed payload for offline demos without an API key.
type StaticAdvisor struct {
	Out ProposalPayload
}

func (s *StaticAdvisor) Advise(ctx context.Context, req Request) (ProposalPayload, error) {
	_ = ctx
	_ = req
	return s.Out, nil
}
