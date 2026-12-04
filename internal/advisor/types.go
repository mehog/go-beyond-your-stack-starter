package advisor

// ProposalPayload is the strict JSON shape returned by the LLM.
type ProposalPayload struct {
	BridgeNotes string     `json:"bridge_notes"`
	Proposals   []Proposal `json:"proposals"`
}

type Proposal struct {
	Type       string `json:"type"`
	GraphID    int64  `json:"graph_id,omitempty"`
	AfterGraph int64  `json:"after_graph_id,omitempty"`
	Rationale  string `json:"rationale"`
}
