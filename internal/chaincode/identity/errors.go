package identity

import "errors"

var (
	ErrIdentityNotFound = errors.New("identity not found")
	ErrInvalidSignature = errors.New("invalid signature")
)
