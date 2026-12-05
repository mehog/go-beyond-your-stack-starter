package app

// API groups application use-cases for HTTP adapters.
type API struct {
	Service          *Service
	ProfileID        int64
	DemoResetEnabled bool
}
