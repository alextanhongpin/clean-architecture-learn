// Command server runs the example API. It is the composition root: the only
// place that knows every layer and connects them.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/mail"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/controller"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

// deliveryTimeout limits one delivery, so that a mail system that hangs does not
// stop the relay forever.
const deliveryTimeout = 10 * time.Second

// handler handles one event from the outbox.
type handler func(context.Context, notifications.EventID, accounts.Event) error

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(ctx, logger, os.Stdout, os.Getenv("ADDR")); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run serves the API until ctx ends. It writes outgoing mail to mailOut.
func run(ctx context.Context, logger *slog.Logger, mailOut io.Writer, addr string) error {
	if addr == "" {
		addr = "localhost:8080"
	}

	db := new(memory.DB)
	account, deliver := connect(db, mail.New(mailOut), logger)

	srv := &http.Server{
		Handler:           controller.New(account, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Open the port before logging, so that "listening" is true and a taken port
	// is reported at once.
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	logger.Info("listening", "addr", ln.Addr().String())

	go relay(ctx, logger, db, deliver)

	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// connect builds the features on db. The second result delivers outbox events to
// the feature that handles them.
func connect(db *memory.DB, mailer notificationsuc.Mailer, logger *slog.Logger) (*accountsuc.Account, handler) {
	// Func types are invariant in Go, so this closure turns the adapter's
	// *memory.Tx into the accountsuc.AccountStore port. The compiler checks it.
	inTx := func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
		return db.InTx(ctx, func(ctx context.Context, tx *memory.Tx) error { return fn(ctx, tx) })
	}
	account := accountsuc.NewAccount(inTx, db)
	notifier := notificationsuc.NewNotifier(db, mailer)

	return account, func(ctx context.Context, id notifications.EventID, event accounts.Event) error {
		ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)
		defer cancel()

		var user accounts.UserID
		var err error
		switch e := event.(type) {
		case accounts.UserRegistered:
			user = e.UserID
			err = notifier.SendConfirmation(ctx, id, issue(account, e.UserID))
		case accounts.EmailConfirmed:
			user = e.UserID // Nobody needs to be told.
		default:
			err = fmt.Errorf("unhandled event %T", event)
		}
		if err != nil {
			return fmt.Errorf("deliver event %d: %w", id, err)
		}
		logger.InfoContext(ctx, "event delivered", "event_id", id, "user_id", user)
		return nil
	}
}

// issue lets Notifications ask Accounts for a token without either feature
// knowing the other. A confirmed user needs no mail.
func issue(account *accountsuc.Account, user accounts.UserID) notificationsuc.IssueFunc {
	return func(ctx context.Context) (notificationsuc.Message, bool, error) {
		issued, err := account.IssueToken(ctx, user)
		if errors.Is(err, accounts.ErrAlreadyConfirmed) {
			return notificationsuc.Message{}, false, nil
		}
		if err != nil {
			return notificationsuc.Message{}, false, err
		}
		return notificationsuc.Message{To: string(issued.Email), Token: issued.Token}, true, nil
	}
}

// relay delivers outbox events once a second until ctx ends.
func relay(ctx context.Context, logger *slog.Logger, db *memory.DB, deliver handler) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := db.Relay(ctx, deliver); err != nil && !errors.Is(err, context.Canceled) {
				logger.ErrorContext(ctx, "relay events", "error", err)
			}
		}
	}
}
