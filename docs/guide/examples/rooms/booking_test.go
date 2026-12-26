package rooms_test

import (
	"errors"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/rooms"
)

func TestNewBooking(t *testing.T) {
	evening := time.Date(2026, 3, 1, 22, 0, 0, 0, time.UTC)
	tests := map[string]struct {
		leave time.Time
		want  error
	}{
		"next morning": {evening.Add(10 * time.Hour), nil},
		"same day":     {evening.Add(time.Hour), rooms.ErrStayTooShort},
		"day before":   {evening.AddDate(0, 0, -1), rooms.ErrStayTooShort},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := rooms.NewBooking("1", 7, evening, tt.leave); !errors.Is(err, tt.want) {
				t.Errorf("NewBooking() = %v, want %v", err, tt.want)
			}
		})
	}
}
