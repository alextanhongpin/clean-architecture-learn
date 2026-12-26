// Package script is an admin screen for tags as a transaction script: each
// request is one SQL statement.
package script

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
)

type tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// New returns the routes GET /tags and PUT /tags/{id}.
func New(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tags", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), `SELECT id, name FROM tags ORDER BY name`)
		if err != nil {
			fail(w, err)
			return
		}
		defer rows.Close()
		tags := []tag{}
		for rows.Next() {
			var t tag
			if err := rows.Scan(&t.ID, &t.Name); err != nil {
				fail(w, err)
				return
			}
			tags = append(tags, t)
		}
		if err := rows.Err(); err != nil {
			fail(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(tags)
	})
	mux.HandleFunc("PUT /tags/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name string }
		id, idErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || idErr != nil || in.Name == "" {
			http.Error(w, "a numeric id and a name are required", http.StatusBadRequest)
			return
		}
		result, err := db.ExecContext(r.Context(), `UPDATE tags SET name = $2 WHERE id = $1`, id, in.Name)
		if err != nil {
			fail(w, err)
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			http.Error(w, "not found: tag", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func fail(w http.ResponseWriter, err error) {
	slog.Error("tags", "error", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
