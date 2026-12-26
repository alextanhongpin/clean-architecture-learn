package accounts

// Event is a closed set: the unexported method means only this package can
// add variants, so a type switch over Event can be checked by reading this file.
type Event interface{ event() }

// UserRegistered is recorded when a user signs up with an unconfirmed email.
// There is no token yet: whoever sends the mail asks for one.
type UserRegistered struct {
	UserID UserID
}

// ConfirmationRequested is recorded when a user asks for a new confirmation mail.
type ConfirmationRequested struct {
	UserID UserID
}

// EmailConfirmed is recorded when a user proves ownership of their email.
type EmailConfirmed struct {
	UserID UserID
}

func (UserRegistered) event()        {}
func (ConfirmationRequested) event() {}
func (EmailConfirmed) event()        {}
