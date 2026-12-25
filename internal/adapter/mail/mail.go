// Package mail stands in for a mail provider by printing each mail.
package mail

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

// rejectedDomain is the end of every address that Mailer rejects, so that the
// rejected path can be tried by hand.
const rejectedDomain = "@invalid.example"

// Compile-time check that the adapter still satisfies its port.
var _ notificationsuc.Mailer = (*Mailer)(nil)

// Mailer prints mail to a writer.
type Mailer struct{ w io.Writer }

// New returns a Mailer that prints to w.
func New(w io.Writer) *Mailer { return &Mailer{w: w} }

// SendConfirmation prints the mail, with the raw token. It returns
// notifications.ErrRejected for an address that ends in @invalid.example. It
// checks ctx before it prints, but cannot interrupt a write that hangs.
func (m *Mailer) SendConfirmation(ctx context.Context, msg notificationsuc.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.HasSuffix(msg.To, rejectedDomain) {
		return notifications.ErrRejected
	}
	_, err := fmt.Fprintf(m.w, "to %s: your confirmation token is %s\n", msg.To, string(msg.Token))
	return err
}
