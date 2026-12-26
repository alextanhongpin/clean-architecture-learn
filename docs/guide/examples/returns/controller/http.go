// Package controller offers returns over HTTP.
package controller

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// Returns is what the handler needs from the use case layer.
type Returns interface {
	Return(ctx context.Context, orderID string) error
}

// New answers POST /returns.
func New(returns Returns) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			OrderID string `json:"order_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.OrderID == "" {
			http.Error(w, "order_id is required", http.StatusBadRequest)
			return
		}
		if err := returns.Return(r.Context(), in.OrderID); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrConflict):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, domain.ErrExpired):
		http.Error(w, err.Error(), http.StatusGone)
	default:
		slog.Error("return order", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
