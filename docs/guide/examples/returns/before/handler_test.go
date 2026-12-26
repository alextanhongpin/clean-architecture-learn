package before_test

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns/before"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns/postgres"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres/pgtest"
)

// The handler reads the clock itself. So this test cannot check the limit, only a
// minute on either side of it.
func TestReturnNearTheLimit(t *testing.T) {
	const days30 = 30 * 24 * time.Hour
	for age, want := range map[time.Duration]int{days30 - time.Minute: 204, days30 + time.Minute: 410} {
		db := pgtest.Connect(t, pgtest.Schema(t))
		if _, err := db.ExecContext(t.Context(), postgres.Schema); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(t.Context(),
			`INSERT INTO orders VALUES ('1', 'ann@example.com', $1)`, time.Now().Add(-age)); err != nil {
			t.Fatal(err)
		}
		h := &before.Handler{DB: db, SendMail: func(string, string) error { return nil }}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "POST", "/returns", strings.NewReader(`{"order_id":"1"}`)))
		if w.Code != want {
			t.Errorf("after %s: got %d, want %d", age, w.Code, want)
		}
	}
}
