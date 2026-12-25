package accounts

import (
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// Specific errors wrap exactly one kind.
var (
	ErrNameRequired  = fmt.Errorf("%w: name is required", domain.ErrInvalid)
	ErrEmailFormat   = fmt.Errorf("%w: email is malformed", domain.ErrInvalid)
	ErrTokenRequired = fmt.Errorf("%w: confirmation token is required", domain.ErrInvalid)
	ErrCursorUnknown = fmt.Errorf("%w: cursor matches no user", domain.ErrInvalid)
	ErrUserNotFound  = fmt.Errorf("%w: user", domain.ErrNotFound)
	ErrEmailTaken    = fmt.Errorf("%w: email is taken", domain.ErrConflict)
	ErrTokenExpired  = fmt.Errorf("%w: confirmation token is older than %s", domain.ErrExpired, ConfirmWithin)
)
