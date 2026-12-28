package controller

import (
	"strconv"
	"testing"
	"testing/synctest"
	"time"
)

// A stranger chooses the keys, so the limiter must forget them.
func TestLimiterForgetsKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLimiter(1, time.Minute)
		for i := range 1000 {
			if err := l.take(strconv.Itoa(i)); err != nil {
				t.Fatal(err)
			}
		}
		time.Sleep(time.Minute)
		if err := l.take("last"); err != nil {
			t.Fatal(err)
		}
		if got := len(l.resets); got != 1 {
			t.Errorf("the limiter remembers %d keys, want 1", got)
		}
	})
}
