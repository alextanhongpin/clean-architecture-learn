// Package controller reads users from a CSV file. Like the HTTP controller, it
// parses input, calls a use case and reports the result.
package controller

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
)

// Accounts is what the import needs from the use case layer.
type Accounts interface {
	Register(ctx context.Context, name string, email accounts.Email) (accounts.UserID, error)
}

// Import registers a user for each line of file, which holds a name and an email
// address. It reports a line that breaks a rule to out and goes on. It stops at
// any other error, because the next line would probably fail too.
func Import(ctx context.Context, users Accounts, file io.Reader, out io.Writer) error {
	lines := csv.NewReader(file)
	lines.FieldsPerRecord = 2
	registered, refused := 0, 0
	defer func() { fmt.Fprintf(out, "%d registered, %d refused\n", registered, refused) }()
	for {
		fields, err := lines.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}
		line, _ := lines.FieldPos(0)

		_, err = users.Register(ctx, fields[0], accounts.Email(fields[1]))
		switch {
		case err == nil:
			registered++
		case errors.Is(err, domain.ErrInvalid), errors.Is(err, domain.ErrConflict):
			refused++
			fmt.Fprintf(out, "line %d: %s\n", line, strings.ReplaceAll(err.Error(), "\n", "; "))
		default:
			return fmt.Errorf("line %d: %w", line, err)
		}
	}
}
