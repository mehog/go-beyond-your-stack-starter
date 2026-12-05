package advisor

// ProposalPayload is persisted advisor output (LLM fields plus server-owned preview).
type ProposalPayload struct {
	BridgeNotes string     `json:"bridge_notes"`
	Proposals   []Proposal `json:"proposals"`
	Title       string     `json:"title,omitempty"`
	Before      []string   `json:"before,omitempty"`
	After       []string   `json:"after,omitempty"`
	PathKeys    []string   `json:"pathKeys,omitempty"`
}

type Proposal struct {
	Type       string `json:"type"`
	GraphID    int64  `json:"graph_id,omitempty"`
	AfterGraph int64  `json:"after_graph_id,omitempty"`
	Rationale  string `json:"rationale"`
}
