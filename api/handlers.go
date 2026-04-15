package api

import (
	"encoding/json"
	"net/http"

	"ascendium/game"
)

// submitRequest is the JSON body accepted by POST /submit.
type submitRequest struct {
	UserID  int  `json:"user_id"`
	Correct bool `json:"correct"`
}

// submitResponse is the JSON ack returned to the client.
type submitResponse struct {
	OK bool `json:"ok"`
}

// Handler bundles the dependencies shared by every HTTP handler.
type Handler struct {
	engine *game.Engine
}

// NewHandler builds a Handler wired to the given game engine.
func NewHandler(engine *game.Engine) *Handler {
	return &Handler{engine: engine}
}

// Submit decodes a user answer and forwards it to the Game Engine.
func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req submitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	h.engine.Evaluate(req.UserID, req.Correct)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(submitResponse{OK: true})
}

// Healthz is a trivial readiness probe used during startup.
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
