package controller_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/importusers/controller"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

func TestImport(t *testing.T) {
	db := new(memory.DB)
	inTx := func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
		return db.InTx(ctx, func(ctx context.Context, tx *memory.Tx) error { return fn(ctx, tx) })
	}
	account := accountsuc.NewAccount(inTx, db)

	const file = "Ann,ann@example.com\n" +
		"Bob,bob\n" +
		",\n" +
		"\"Cem, Jr.\",cem@example.com\n" +
		"Ann,ann@example.com\n"
	const want = "line 2: invalid: email is malformed\n" +
		"line 3: invalid: name is required; invalid: email is malformed\n" +
		"line 5: conflict: email is taken\n" +
		"2 registered, 3 refused\n"
	var out strings.Builder
	if err := controller.Import(t.Context(), account, strings.NewReader(file), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != want {
		t.Errorf("printed:\n%s\nwant:\n%s", out.String(), want)
	}
	page, err := account.ListUsers(t.Context(), "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Users) != 2 || page.Users[0].Name != "Ann" || page.Users[1].Name != "Cem, Jr." {
		t.Errorf("stored %+v, want Ann and Cem, Jr.", page.Users)
	}
}

// down fails as an adapter does when it cannot reach its database.
type down struct{ calls int }

var errDown = errors.New("cannot connect")

func (d *down) Register(context.Context, string, accounts.Email) (accounts.UserID, error) {
	d.calls++
	return "", errDown
}

func TestImportStopsAtUnknownError(t *testing.T) {
	var out strings.Builder
	var d down
	err := controller.Import(t.Context(), &d, strings.NewReader("Ann,ann@example.com\nBob,bob@example.com\n"), &out)
	if !errors.Is(err, errDown) || d.calls != 1 {
		t.Errorf("Import() = %v after %d calls, want %v after 1", err, d.calls, errDown)
	}
}

func TestImportStopsAtMalformedLine(t *testing.T) {
	var out strings.Builder
	err := controller.Import(t.Context(), new(down), strings.NewReader("Ann\n"), &out)
	if err == nil || !strings.Contains(err.Error(), "line 1") || errors.Is(err, errDown) {
		t.Errorf("Import() = %v, want an error that names line 1", err)
	}
}
