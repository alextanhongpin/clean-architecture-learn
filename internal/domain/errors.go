// Package domain holds what every feature's business rules share: the error
// kinds and Secret. The rules themselves are in one sub-package per feature.
package domain

import "errors"

// Error kinds. Each feature wraps them in its own specific errors. Outer layers
// branch on the kinds with errors.Is, so adding a specific error never requires
// a change in the presentation layer.
var (
	ErrInvalid  = errors.New("invalid")
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrExpired  = errors.New("expired")
)
