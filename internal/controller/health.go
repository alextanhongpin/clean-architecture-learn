package controller

import (
	"context"
	"net/http"
)

type healthResponse struct {
	Status string `json:"status"`
}

// live checks nothing else: a restart of this process would not repair a database.
func (h *handler) live(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, http.StatusOK, healthResponse{Status: "ok"})
}

// ready logs why a check failed, and hides it from the client.
func (h *handler) ready(check func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
		defer cancel()
		if err := check(ctx); err != nil {
			h.logger.WarnContext(ctx, "not ready", "error", err)
			h.respond(w, r, http.StatusServiceUnavailable, errorResponse{Error: "not ready"})
			return
		}
		h.respond(w, r, http.StatusOK, healthResponse{Status: "ok"})
	}
}
