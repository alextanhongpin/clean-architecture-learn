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

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/controller"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(ctx, logger, os.Stdout, os.Getenv("ADDR")); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run serves the API until ctx ends. It writes outgoing mail to mail.
func run(ctx context.Context, logger *slog.Logger, mail io.Writer, addr string) error {
	if addr == "" {
		addr = "localhost:8080"
	}

	db := new(memory.DB)
	// Func types are invariant in Go, so this closure turns the adapter's
	// *memory.Tx into the accountsuc.AccountStore port. The compiler checks it.
	inTx := func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
		return db.InTx(ctx, func(ctx context.Context, tx *memory.Tx) error { return fn(ctx, tx) })
	}
	accounts := accountsuc.NewAccount(inTx, db)

	srv := &http.Server{
		Handler:           controller.New(accounts, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Open the port before logging, so that "listening" is true and a taken port
	// is reported at once.
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	logger.Info("listening", "addr", ln.Addr().String())

	go relay(ctx, logger, mail, db)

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

// relay delivers outbox events once a second until ctx ends.
func relay(ctx context.Context, logger *slog.Logger, mail io.Writer, db *memory.DB) {
	send := func(ctx context.Context, event accounts.Event) error { return sendMail(ctx, mail, event) }
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := db.Relay(ctx, send); err != nil && !errors.Is(err, context.Canceled) {
				logger.ErrorContext(ctx, "relay events", "error", err)
			}
		}
	}
}

// sendMail stands in for a mail adapter by printing to w.
func sendMail(_ context.Context, w io.Writer, event accounts.Event) error {
	switch e := event.(type) {
	case accounts.UserRegistered:
		_, err := fmt.Fprintf(w, "to %s: your confirmation token is %s\n", e.Email, string(e.Token))
		return err
	case accounts.EmailConfirmed:
		return nil // Nobody needs to be told.
	default:
		return fmt.Errorf("unhandled event %T", event)
	}
}
