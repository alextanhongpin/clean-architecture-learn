package accounts

import (
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// Specific errors wrap exactly one kind.
var (
	ErrNameRequired     = fmt.Errorf("%w: name is required", domain.ErrInvalid)
	ErrNameFormat       = fmt.Errorf("%w: name contains control characters", domain.ErrInvalid)
	ErrEmailFormat      = fmt.Errorf("%w: email is malformed", domain.ErrInvalid)
	ErrTokenRequired    = fmt.Errorf("%w: confirmation token is required", domain.ErrInvalid)
	ErrCursorUnknown    = fmt.Errorf("%w: cursor matches no user", domain.ErrInvalid)
	ErrUserNotFound     = fmt.Errorf("%w: user", domain.ErrNotFound)
	ErrEmailTaken       = fmt.Errorf("%w: email is taken", domain.ErrConflict)
	ErrAlreadyConfirmed = fmt.Errorf("%w: email is already confirmed", domain.ErrConflict)
	ErrTokenStillValid  = fmt.Errorf("%w: the last confirmation token still works", domain.ErrConflict)
	ErrTokenExpired     = fmt.Errorf("%w: confirmation token is older than %s", domain.ErrExpired, ConfirmWithin)
)
