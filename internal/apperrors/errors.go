// Package apperrors holds the application's shared error definitions.
// Callers classify errors with errors.Is; the HTTP layer maps them to status codes.
package apperrors

import "errors"

var (
	// ErrInvalidInput means the caller supplied input that cannot be processed.
	ErrInvalidInput = errors.New("invalid input")

	// ErrOutOfRange means a result cannot be represented as a finite number.
	ErrOutOfRange = errors.New("result out of range")
)
