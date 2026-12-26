// Package tags_test checks that both versions of the admin screen behave the same.
package tags_test

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/tags/layered/controller"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/tags/layered/postgres"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/tags/layered/usecase"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/tags/script"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres/pgtest"
)

func TestBothVersionsBehaveTheSame(t *testing.T) {
	versions := map[string]func(*sql.DB) http.Handler{
		"script":  script.New,
		"layered": func(db *sql.DB) http.Handler { return controller.New(usecase.NewTags(postgres.New(db))) },
	}
	for name, build := range versions {
		t.Run(name, func(t *testing.T) {
			db := pgtest.Connect(t, pgtest.Schema(t))
			if _, err := db.ExecContext(t.Context(), `CREATE TABLE tags (id bigint PRIMARY KEY, name text NOT NULL)`); err != nil {
				t.Fatal(err)
			}
			h := build(db)
			call := func(method, path, body string, status int, want string) {
				t.Helper()
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body)))
				if got := strings.TrimSpace(w.Body.String()); w.Code != status || got != want {
					t.Errorf("%s %s: got %d %s, want %d %s", method, path, w.Code, got, status, want)
				}
			}
			call("GET", "/tags", "", 200, `[]`)
			if _, err := db.ExecContext(t.Context(), `INSERT INTO tags VALUES (1, 'sale'), (2, 'new')`); err != nil {
				t.Fatal(err)
			}
			call("PUT", "/tags/1", `{"name":"last chance"}`, 204, "")
			call("PUT", "/tags/1", `{}`, 400, "a numeric id and a name are required")
			call("PUT", "/tags/x", `{"name":"x"}`, 400, "a numeric id and a name are required")
			call("PUT", "/tags/3", `{"name":"x"}`, 404, "not found: tag")
			call("GET", "/tags", "", 200, `[{"id":1,"name":"last chance"},{"id":2,"name":"new"}]`)
		})
	}
}
