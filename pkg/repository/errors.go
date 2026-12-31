package repository

import (
	"errors"
	"fmt"
)

// TransientError indicates a temporary backend failure that warrants a retry.
// Transient errors include network timeouts, connection pool exhaustion, or transient SQL deadlock timeouts.
var ErrTransient = errors.New("transient infrastructure error")

// IsTransient checks if an error is a transient error that should be retried.
func IsTransient(err error) bool {
	return errors.Is(err, ErrTransient)
}

// TransientErrorf creates a transient error with a formatted message.
func TransientErrorf(format string, args ...interface{}) error {
	return fmt.Errorf("%w: %s", ErrTransient, fmt.Sprintf(format, args...))
}