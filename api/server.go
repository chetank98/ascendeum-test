// Package api exposes the HTTP endpoint that receives user answer
// submissions and forwards them to the Game Engine for evaluation.
package api

import (
	"net/http"

	"ascendium/config"
	"ascendium/game"
)

// NewServer builds the HTTP server: constructs the handler, registers
// routes, and applies defensive timeouts. No routing or handler logic
// lives here — see routes.go and handlers.go respectively.
func NewServer(addr string, engine *game.Engine) *http.Server {
	mux := http.NewServeMux()
	registerRoutes(mux, NewHandler(engine))

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: config.ReadHeaderTimeout,
		ReadTimeout:       config.ReadTimeout,
		WriteTimeout:      config.WriteTimeout,
	}
}
