// Command importusers registers the users in a CSV file, in the database that the
// server uses. The running server then sends their confirmation mails.
//
//	DATABASE_URL=postgres://... go run ./docs/guide/examples/importusers users.csv
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/importusers/controller"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Getenv("DATABASE_URL"), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "import stopped:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, databaseURL string, args []string, out io.Writer) (err error) {
	if databaseURL == "" || len(args) != 1 {
		return errors.New("usage: DATABASE_URL=postgres://... importusers <file.csv>")
	}
	file, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer file.Close()
	db, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	account := accountsuc.NewAccount(func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
		return db.InTx(ctx, func(ctx context.Context, tx *postgres.Tx) error { return fn(ctx, tx) })
	}, db)
	return controller.Import(ctx, account, file, out)
}
