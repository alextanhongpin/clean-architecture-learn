package returns_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns/before"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns/controller"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns/postgres"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns/usecase"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres/pgtest"
)

// Splitting the handler must not change what a client sees.
func TestBothVersionsBehaveTheSame(t *testing.T) {
	versions := map[string]func(*sql.DB, *mails) http.Handler{
		"before": func(db *sql.DB, m *mails) http.Handler {
			return &before.Handler{DB: db, SendMail: m.send}
		},
		"after": func(db *sql.DB, m *mails) http.Handler {
			return controller.New(usecase.NewReturns(postgres.New(db), m, time.Now))
		},
	}
	for name, build := range versions {
		t.Run(name, func(t *testing.T) {
			db := pgtest.Connect(t, pgtest.Schema(t))
			if _, err := db.ExecContext(t.Context(), postgres.Schema+`
				INSERT INTO orders VALUES
					('new', 'ann@example.com', now() - interval '1 day'),
					('label fails', 'down@example.com', now()),
					('old', 'bob@example.com', now() - interval '31 days'),
					('on its way', 'cem@example.com', NULL)`); err != nil {
				t.Fatal(err)
			}
			var sent mails
			h := build(db, &sent)
			steps := []struct {
				body, want string
				status     int
			}{
				{`{"order_id":"new"}`, "", 204},
				{`{"order_id":"new"}`, "conflict: order is already returned", 409},
				{`{"order_id":"old"}`, "expired: order was delivered more than 30 days ago", 410},
				{`{"order_id":"on its way"}`, "conflict: order is not delivered yet", 409},
				{`{"order_id":"unknown"}`, "not found: order", 404},
				{`{}`, "order_id is required", 400},
				// Neither version repairs this: the return is saved, the label is lost.
				{`{"order_id":"label fails"}`, "internal error", 500},
				{`{"order_id":"label fails"}`, "conflict: order is already returned", 409},
			}
			for _, step := range steps {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "POST", "/returns", strings.NewReader(step.body)))
				if got := strings.TrimSpace(w.Body.String()); w.Code != step.status || got != step.want {
					t.Errorf("%s: got %d %q, want %d %q", step.body, w.Code, got, step.status, step.want)
				}
			}
			if want := []string{"to ann@example.com: your return label for order new"}; !slices.Equal(sent.texts, want) {
				t.Errorf("sent %q, want %q", sent.texts, want)
			}
		})
	}
}

// mails records mail. It cannot reach down@example.com.
type mails struct{ texts []string }

func (m *mails) send(to, text string) error {
	if to == "down@example.com" {
		return errors.New("mail system is down")
	}
	m.texts = append(m.texts, "to "+to+": "+text)
	return nil
}

func (m *mails) SendReturnLabel(_ context.Context, to, orderID string) error {
	return m.send(to, "your return label for order "+orderID)
}
