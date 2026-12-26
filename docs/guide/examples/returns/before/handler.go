// Package before returns an order in one HTTP handler, without layers.
package before

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// Handler answers POST /returns.
type Handler struct {
	DB       *sql.DB
	SendMail func(to, text string) error
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OrderID string `json:"order_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.OrderID == "" {
		http.Error(w, "order_id is required", http.StatusBadRequest)
		return
	}
	var email string
	var delivered, returned sql.NullTime
	err := h.DB.QueryRowContext(r.Context(),
		`SELECT email, delivered_at, returned_at FROM orders WHERE id = $1`, in.OrderID).
		Scan(&email, &delivered, &returned)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "not found: order", http.StatusNotFound)
		return
	}
	if err != nil {
		h.fail(w, err)
		return
	}
	if !delivered.Valid {
		http.Error(w, "conflict: order is not delivered yet", http.StatusConflict)
		return
	}
	if returned.Valid {
		http.Error(w, "conflict: order is already returned", http.StatusConflict)
		return
	}
	if time.Since(delivered.Time) > 30*24*time.Hour {
		http.Error(w, "expired: order was delivered more than 30 days ago", http.StatusGone)
		return
	}
	result, err := h.DB.ExecContext(r.Context(),
		`UPDATE orders SET returned_at = now() WHERE id = $1 AND returned_at IS NULL`, in.OrderID)
	if err != nil {
		h.fail(w, err)
		return
	}
	if n, err := result.RowsAffected(); err != nil {
		h.fail(w, err)
		return
	} else if n == 0 { // Another request was faster.
		http.Error(w, "conflict: order is already returned", http.StatusConflict)
		return
	}
	if err := h.SendMail(email, "your return label for order "+in.OrderID); err != nil {
		h.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	slog.Error("return order", "error", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
