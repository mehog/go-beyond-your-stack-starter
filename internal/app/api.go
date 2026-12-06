package app

// API groups application use-cases for HTTP adapters.
type API struct {
	Service          *Service
	ProfileID        int64
	DemoResetEnabled bool
	// AdvisorSimulateV1Base is the OpenAI-compatible root (e.g. http://127.0.0.1:8080/v1) for UI demo 503.
	AdvisorSimulateV1Base string
}
