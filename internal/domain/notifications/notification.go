// Package notifications holds the business rules for telling users about events.
// It performs no I/O, reads no clock and imports only the shared domain package.
package notifications

import (
	"fmt"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// ErrRejected means that an address can never receive mail, so trying again is
// useless.
var ErrRejected = fmt.Errorf("%w: address is rejected by the mail system", domain.ErrInvalid)

// EventID identifies the event that a notification answers. An event that is
// delivered again keeps its ID.
type EventID int64

// Result is how a notification ended. A temporary failure is not a result.
type Result string

const (
	Sent     Result = "sent"     // The mail system accepted the mail.
	Rejected Result = "rejected" // The address can never receive mail.
)

// Notification records the result for one event. It holds no address, token or
// user ID.
type Notification struct {
	EventID    EventID
	Result     Result
	RecordedAt time.Time
}
