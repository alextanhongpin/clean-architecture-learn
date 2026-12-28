// Package domain holds the error kinds that the worked examples share.
package domain

import "errors"

// Error kinds. Each example wraps them in its own specific errors. Outer layers
// branch on the kinds with errors.Is, so adding a specific error never requires
// a change in the presentation layer.
var (
	ErrInvalid  = errors.New("invalid")
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrExpired  = errors.New("expired")
)
