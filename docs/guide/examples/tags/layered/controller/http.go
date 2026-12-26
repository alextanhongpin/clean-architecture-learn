// Package controller offers tags over HTTP.
package controller

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/tags/layered"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// Tags is what the handlers need from the use case layer.
type Tags interface {
	List(context.Context) ([]layered.Tag, error)
	Rename(ctx context.Context, id int64, name string) error
}

type tagResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// New returns the routes GET /tags and PUT /tags/{id}.
func New(tags Tags) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tags", func(w http.ResponseWriter, r *http.Request) {
		list, err := tags.List(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		out := []tagResponse{}
		for _, t := range list {
			out = append(out, tagResponse{t.ID, t.Name})
		}
		_ = json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("PUT /tags/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name string }
		id, idErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || idErr != nil || in.Name == "" {
			http.Error(w, "a numeric id and a name are required", http.StatusBadRequest)
			return
		}
		if err := tags.Rename(r.Context(), id, in.Name); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	slog.Error("tags", "error", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
