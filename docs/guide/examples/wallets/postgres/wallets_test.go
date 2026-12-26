package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/lib/pq"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/wallets"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/wallets/postgres"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/wallets/usecase"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres/pgtest"
)

func TestTransferSavesBothOrNeither(t *testing.T) {
	pool := open(t)
	transfers := usecase.NewTransfers(postgres.New(pool).InTx)

	if err := transfers.Transfer(t.Context(), "ann", "bob", 80); err != nil {
		t.Fatal(err)
	}
	wantBalances(t, pool, 20, 80, 0)
	if err := transfers.Transfer(t.Context(), "ann", "bob", 80); !errors.Is(err, wallets.ErrNotEnoughBalance) {
		t.Errorf("Transfer() = %v, want %v", err, wallets.ErrNotEnoughBalance)
	}
	if err := transfers.Transfer(t.Context(), "ann", "dan", 10); !errors.Is(err, wallets.ErrWalletNotFound) {
		t.Errorf("Transfer() = %v, want %v", err, wallets.ErrWalletNotFound)
	}
	if err := transfers.Transfer(t.Context(), "ann", "ann", 10); !errors.Is(err, wallets.ErrSameWallet) {
		t.Errorf("Transfer() = %v, want %v", err, wallets.ErrSameWallet)
	}

	// The first save is undone when the second one fails.
	errBoom := errors.New("boom")
	failing := usecase.NewTransfers(func(ctx context.Context, fn func(context.Context, usecase.WalletStore) error) error {
		return postgres.New(pool).InTx(ctx, func(ctx context.Context, store usecase.WalletStore) error {
			return fn(ctx, &failSecondSave{WalletStore: store, err: errBoom})
		})
	})
	if err := failing.Transfer(t.Context(), "ann", "bob", 10); !errors.Is(err, errBoom) {
		t.Errorf("Transfer() = %v, want %v", err, errBoom)
	}
	wantBalances(t, pool, 20, 80, 0)
}

type failSecondSave struct {
	usecase.WalletStore
	saves int
	err   error
}

func (s *failSecondSave) SaveWallet(ctx context.Context, w *wallets.Wallet) error {
	if s.saves++; s.saves == 2 {
		return s.err
	}
	return s.WalletStore.SaveWallet(ctx, w)
}

// Ann has 100 and sends 80 to Bob. Before that commits, she sends 80 to Cem.
func TestSecondTransferWaitsForFirst(t *testing.T) {
	pool := open(t)
	db := postgres.New(pool)
	second := make(chan error, 1)

	first := usecase.NewTransfers(func(ctx context.Context, fn func(context.Context, usecase.WalletStore) error) error {
		return db.InTx(ctx, func(ctx context.Context, store usecase.WalletStore) error {
			return fn(ctx, &afterLoad{WalletStore: store, do: func() {
				done := make(chan struct{})
				go func() {
					defer close(done)
					second <- usecase.NewTransfers(db.InTx).Transfer(ctx, "ann", "cem", 80)
				}()
				waitUntilBlocked(t, pool, done)
			}})
		})
	})
	if err := first.Transfer(t.Context(), "ann", "bob", 80); err != nil {
		t.Errorf("first transfer = %v, want nil", err)
	}
	if err := <-second; !errors.Is(err, wallets.ErrNotEnoughBalance) {
		t.Errorf("second transfer = %v, want %v", err, wallets.ErrNotEnoughBalance)
	}
	wantBalances(t, pool, 20, 80, 0)
}

// afterLoad calls do between loading and saving.
type afterLoad struct {
	usecase.WalletStore
	do func()
}

func (s *afterLoad) LockWallets(ctx context.Context, a, b wallets.WalletID) (*wallets.Wallet, *wallets.Wallet, error) {
	from, to, err := s.WalletStore.LockWallets(ctx, a, b)
	s.do()
	return from, to, err
}

// waitUntilBlocked returns when a transaction waits for a lock on the wallets of
// this test, or when done is closed because nothing held it up.
func waitUntilBlocked(t *testing.T, pool *sql.DB, done <-chan struct{}) {
	for range 500 {
		var blocked bool
		// A transaction that waits for a row holds a lock of the table meanwhile.
		err := pool.QueryRowContext(t.Context(), `
			SELECT EXISTS (
				SELECT FROM pg_locks waiting JOIN pg_locks held USING (pid)
				WHERE NOT waiting.granted AND held.relation = 'wallets'::regclass
			)`).Scan(&blocked)
		if err != nil {
			t.Error(err)
			return
		}
		if blocked {
			return
		}
		select {
		case <-done:
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
	t.Error("the second transfer neither waits nor ends")
}

// Transfers in both directions lock the same two rows.
func TestOppositeTransfers(t *testing.T) {
	pool := open(t)
	if _, err := pool.ExecContext(t.Context(), `UPDATE wallets SET balance = 100`); err != nil {
		t.Fatal(err)
	}
	transfers := usecase.NewTransfers(postgres.New(pool).InTx)
	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		from, to := wallets.WalletID("ann"), wallets.WalletID("bob")
		if i%2 == 1 {
			from, to = to, from
		}
		wg.Go(func() { errs[i] = transfers.Transfer(t.Context(), from, to, 1) })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Error(err)
	}
	wantBalances(t, pool, 100, 100, 100)
}

// This is why LockWallets sorts: one transaction holds Ann and wants Bob, the
// other holds Bob and wants Ann. Postgres stops one of them.
func TestLockingInOppositeOrderDeadlocks(t *testing.T) {
	pool := open(t)
	lock := func(tx *sql.Tx, id string) error {
		_, err := tx.ExecContext(t.Context(), `SELECT FROM wallets WHERE id = $1 FOR UPDATE`, id)
		return err
	}
	begin := func(id string) *sql.Tx {
		tx, err := pool.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := lock(tx, id); err != nil {
			t.Fatal(err)
		}
		return tx
	}
	a, b := begin("ann"), begin("bob")
	result := make(chan error, 1)
	go func() {
		err := lock(a, "bob")
		_ = a.Rollback() // Lets b go on.
		result <- err
	}()
	errB := lock(b, "ann")
	_ = b.Rollback() // Lets a go on.
	errA := <-result

	pqErr := new(pq.Error)
	if (errA == nil) == (errB == nil) || !errors.As(errors.Join(errA, errB), &pqErr) || pqErr.Code != "40P01" {
		t.Errorf("got %v and %v, want exactly one deadlock (40P01)", errA, errB)
	}
}

// open returns a database where Ann has 100, and Bob and Cem have nothing.
func open(t *testing.T) *sql.DB {
	t.Helper()
	pool := pgtest.Connect(t, pgtest.Schema(t))
	if _, err := pool.ExecContext(t.Context(), postgres.Schema+`
		INSERT INTO wallets VALUES ('ann', 100), ('bob', 0), ('cem', 0)`); err != nil {
		t.Fatal(err)
	}
	return pool
}

func wantBalances(t *testing.T, pool *sql.DB, ann, bob, cem int64) {
	t.Helper()
	var got [3]int64
	err := pool.QueryRowContext(t.Context(), `
		SELECT sum(balance) FILTER (WHERE id = 'ann'), sum(balance) FILTER (WHERE id = 'bob'), sum(balance) FILTER (WHERE id = 'cem')
		FROM wallets`).Scan(&got[0], &got[1], &got[2])
	if err != nil {
		t.Fatal(err)
	}
	if want := [3]int64{ann, bob, cem}; got != want {
		t.Errorf("Ann, Bob and Cem have %v, want %v", got, want)
	}
}
