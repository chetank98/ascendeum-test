package api

import "net/http"

// registerRoutes wires URL paths to handler methods. All routing lives
// here — handler logic lives in handlers.go.
func registerRoutes(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("/submit", h.Submit)
	mux.HandleFunc("/healthz", h.Healthz)
}
