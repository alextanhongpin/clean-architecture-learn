package accounts

import (
	"crypto/sha256"
	"encoding/hex"
	"net/mail"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// maxEmailBytes is the longest address that mail systems accept.
const maxEmailBytes = 254

// UserID is a defined type so that it cannot be swapped with another string
// argument by accident.
type UserID string

// Email is a value object. Go cannot forbid Email("junk") or a zero value, so
// the type exposes Validate and the entity that owns it calls Validate.
type Email string

// Validate reports ErrEmailFormat unless e is a bare address of at most
// maxEmailBytes.
func (e Email) Validate() error {
	if len(e) > maxEmailBytes {
		return ErrEmailFormat
	}
	addr, err := mail.ParseAddress(string(e))
	if err != nil || addr.Address != string(e) {
		return ErrEmailFormat
	}
	return nil
}

// Token is a secret that proves ownership of an email address. It is an alias,
// so that the value can cross to another feature without a conversion.
type Token = domain.Secret

// TokenHash is the hex SHA-256 of a Token, and the only form that is stored. It
// is empty when there is no token.
type TokenHash string

// HashToken returns the hash of token. A plain hash is enough only because a
// token is random and has at least 128 bits, so nobody can guess it.
func HashToken(token Token) TokenHash {
	sum := sha256.Sum256([]byte(token))
	return TokenHash(hex.EncodeToString(sum[:]))
}
