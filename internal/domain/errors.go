package domain

import (
	"errors"
	"fmt"
)

// Error kinds. Outer layers branch on these with errors.Is, so adding a new
// specific error below never requires a change in the presentation layer.
var (
	ErrInvalid  = errors.New("invalid")
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrExpired  = errors.New("expired")
)

// Specific errors wrap exactly one kind.
var (
	ErrNameRequired  = fmt.Errorf("%w: name is required", ErrInvalid)
	ErrEmailFormat   = fmt.Errorf("%w: email is malformed", ErrInvalid)
	ErrTokenRequired = fmt.Errorf("%w: confirmation token is required", ErrInvalid)
	ErrUserNotFound  = fmt.Errorf("%w: user", ErrNotFound)
	ErrEmailTaken    = fmt.Errorf("%w: email is taken", ErrConflict)
	ErrTokenExpired  = fmt.Errorf("%w: confirmation token is older than %s", ErrExpired, ConfirmWithin)
)
