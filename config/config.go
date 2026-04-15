// Package config centralizes tunable constants used across the app so
// addresses, timeouts, and sizing can be changed in one place.
package config

import "time"

const (
	// Where the HTTP server binds and the URL mock users post to.
	ServerAddr = ":8080"
	SubmitURL  = "http://localhost:8080/submit"

	// How many mock users to spawn and how large the engine's event
	// buffer should be (>= NumUsers to keep Evaluate non-blocking).
	NumUsers    = 1000
	EventBuffer = 2048

	// Mock user network-lag simulation range, in milliseconds.
	MinDelayMS = 10
	MaxDelayMS = 1000

	// HTTP timeouts — defensive defaults for high concurrency.
	HTTPClientTimeout = 5 * time.Second
	ReadHeaderTimeout = 5 * time.Second
	ReadTimeout       = 10 * time.Second
	WriteTimeout      = 10 * time.Second
	ShutdownTimeout   = 5 * time.Second

	// Time main waits after starting the server before firing mock users.
	ServerStartupDelay = 100 * time.Millisecond
)
