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
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres"
	"github.com/alextanhongpin/clean-architecture-learn/internal/controller"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

const (
	// startTimeout limits how long startup waits for the database.
	startTimeout = 10 * time.Second
	// deliveryTimeout limits one delivery, so that a mail system that hangs does
	// not stop the relay forever.
	deliveryTimeout = 10 * time.Second
	// readTimeout limits how long a request may take to arrive, and how long a
	// connection may stay open without one.
	readTimeout = 10 * time.Second
	// stopTimeout limits how long shutdown waits for requests and the relay.
	stopTimeout = 10 * time.Second
)

// config is what run needs from outside.
type config struct {
	addr        string        // localhost:8080 if empty.
	databaseURL string        // Holds a password, so never log it. Empty means memory.
	mailOut     io.Writer     // Where outgoing mail is printed.
	readTimeout time.Duration // readTimeout if zero.
}

// handler handles one event from the outbox. It is an alias, so that the Relay
// methods of the adapters fit storage.relay.
type handler = func(context.Context, notifications.EventID, accounts.Event) error

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	cfg := config{addr: os.Getenv("ADDR"), databaseURL: os.Getenv("DATABASE_URL"), mailOut: os.Stdout}
	if err := run(ctx, logger, cfg); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run serves the API until ctx ends.
func run(ctx context.Context, logger *slog.Logger, cfg config) error {
	if cfg.addr == "" {
		cfg.addr = "localhost:8080"
	}
	if cfg.readTimeout == 0 {
		cfg.readTimeout = readTimeout
	}

	store, err := openStorage(ctx, cfg.databaseURL)
	if err != nil {
		return err
	}
	account, deliver := connect(store, mail.New(cfg.mailOut), logger)

	srv := &http.Server{
		Handler:           controller.New(account, store.ping, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.readTimeout, // Also the limit for idle connections.
	}

	// Open the port before logging, so that "listening" is true and a taken port
	// is reported at once.
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", cfg.addr)
	if err != nil {
		return errors.Join(err, store.close())
	}
	logger.Info("listening", "addr", ln.Addr().String())
	if cfg.databaseURL == "" {
		logger.Warn("DATABASE_URL is not set, so all data is lost when the process stops")
	}

	relayCtx, stopRelay := context.WithCancel(ctx)
	defer stopRelay()
	relayDone := make(chan struct{})
	go func() {
		defer close(relayDone)
		relay(relayCtx, logger, store.relay, deliver)
	}()

	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()

	var serveErr error
	select {
	case serveErr = <-failed:
	case <-ctx.Done():
	}

	stopRelay()
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopTimeout)
	defer cancel()
	// If one of them does not finish in time, it may still use the database. Leave
	// it open then: the process is about to end, and that closes it too.
	if err := srv.Shutdown(stopCtx); err != nil {
		return errors.Join(serveErr, fmt.Errorf("wait for open requests: %w", err))
	}
	select {
	case <-relayDone:
	case <-stopCtx.Done():
		return errors.Join(serveErr, fmt.Errorf("wait for the relay: %w", stopCtx.Err()))
	}
	return errors.Join(serveErr, store.close())
}

// storage is one storage adapter, as the features and the relay use it.
type storage struct {
	inTx          accountsuc.UnitOfWork
	users         accountsuc.UserLister
	notifications notificationsuc.Store
	relay         func(context.Context, handler) error
	ping          func(context.Context) error // Whether the storage can be reached.
	close         func() error
}

// openStorage uses Postgres if there is a database URL, and memory otherwise. It
// never falls back to memory when the database cannot be reached.
func openStorage(ctx context.Context, databaseURL string) (storage, error) {
	if databaseURL == "" {
		return memoryStorage(new(memory.DB)), nil
	}
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	db, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		return storage{}, err
	}
	return postgresStorage(db), nil
}

// Func types are invariant in Go, so the closures below turn the *Tx of an
// adapter into the accountsuc.AccountStore port. The compiler checks them.

func memoryStorage(db *memory.DB) storage {
	return storage{
		inTx: func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
			return db.InTx(ctx, func(ctx context.Context, tx *memory.Tx) error { return fn(ctx, tx) })
		},
		users:         db,
		notifications: db,
		relay:         db.Relay,
		ping:          func(context.Context) error { return nil },
		close:         func() error { return nil },
	}
}

func postgresStorage(db *postgres.DB) storage {
	return storage{
		inTx: func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
			return db.InTx(ctx, func(ctx context.Context, tx *postgres.Tx) error { return fn(ctx, tx) })
		},
		users:         db,
		notifications: db,
		relay:         db.Relay,
		ping:          db.Ping,
		close:         db.Close,
	}
}

// connect builds the features on store. The second result delivers outbox events
// to the feature that handles them.
func connect(store storage, mailer notificationsuc.Mailer, logger *slog.Logger) (*accountsuc.Account, handler) {
	account := accountsuc.NewAccount(store.inTx, store.users)
	notifier := notificationsuc.NewNotifier(store.notifications, mailer)

	return account, func(ctx context.Context, id notifications.EventID, event accounts.Event) error {
		ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)
		defer cancel()

		var user accounts.UserID
		var err error
		switch e := event.(type) {
		case accounts.UserRegistered:
			user = e.UserID
			err = notifier.SendConfirmation(ctx, id, issue(account, e.UserID))
		case accounts.ConfirmationRequested:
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

// relay delivers outbox events once a second until ctx ends. An error is logged,
// unless it only says that ctx has ended.
func relay(ctx context.Context, logger *slog.Logger, relayEvents func(context.Context, handler) error, deliver handler) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := relayEvents(ctx, deliver)
			if stopped := ctx.Err() != nil && errors.Is(err, context.Canceled); err != nil && !stopped {
				logger.ErrorContext(ctx, "relay events", "error", err)
			}
		}
	}
}
