package controller

import (
	"fmt"
	"maps"
	"net/http"
	"net/netip"
	"sync"
	"time"
)

// limiter allows each key burst requests at once, and then one more every interval.
// It counts in memory, so each server counts for itself and starts again from zero.
type limiter struct {
	burst    int
	interval time.Duration

	mu     sync.Mutex
	resets map[string]time.Time // When a key has its whole burst again.
	swept  time.Time
}

func newLimiter(burst int, interval time.Duration) *limiter {
	return &limiter{burst: burst, interval: interval, resets: make(map[string]time.Time)}
}

// take counts a request, or returns a tooManyRequests error and does not count it.
func (l *limiter) take(key string) error {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	// Forget the keys that have their whole burst, or the map would only grow.
	if whole := time.Duration(l.burst) * l.interval; now.Sub(l.swept) >= whole {
		maps.DeleteFunc(l.resets, func(_ string, reset time.Time) bool { return !reset.After(now) })
		l.swept = now
	}

	reset := l.resets[key]
	if reset.Before(now) {
		reset = now
	}
	if wait := reset.Sub(now) - time.Duration(l.burst-1)*l.interval; wait > 0 {
		return tooManyRequests{wait}
	}
	l.resets[key] = reset.Add(l.interval)
	return nil
}

// tooManyRequests is not a domain error: how often a client may ask is a matter of
// HTTP.
type tooManyRequests struct{ wait time.Duration }

func (e tooManyRequests) Error() string {
	return fmt.Sprintf("too many requests: try again in %d seconds", e.seconds())
}

// seconds rounds up, so that a client that waits this long is not too early.
func (e tooManyRequests) seconds() int {
	return int((e.wait + time.Second - 1) / time.Second)
}

// limitClients refuses a client before its body is read.
func (h *handler) limitClients(l *limiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := l.take(client(r)); err != nil {
			h.fail(w, r, err)
			return
		}
		next(w, r)
	}
}

// client names the sender by its IP address. One IPv6 customer usually has a whole
// /64 network, so that counts as one client. Headers such as X-Forwarded-For are
// ignored, because anyone can set them.
func client(r *http.Request) string {
	addrPort, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	addr := addrPort.Addr().Unmap().WithZone("")
	if addr.Is4() {
		return addr.String()
	}
	return netip.PrefixFrom(addr, 64).Masked().String()
}
