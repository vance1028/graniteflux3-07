package domain

import (
	"errors"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrConflict          = errors.New("conflict")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrCapacityExceeded  = errors.New("capacity exceeded")
	ErrExpired           = errors.New("sample expired")
	ErrIdempotency       = errors.New("idempotency key conflict")
)

// databaseConflict wraps a database-level constraint violation (unique key,
// foreign key, not-null or check constraint) so the original driver error
// remains inspectable via errors.As while errors.Is(err, ErrConflict) holds.
type databaseConflict struct{ err error }

func (d databaseConflict) Error() string { return "database constraint: " + d.err.Error() }
func (d databaseConflict) Unwrap() error { return d.err }
func (d databaseConflict) Is(target error) bool { return target == ErrConflict }

func DatabaseConflict(err error) error {
	if err == nil {
		return nil
	}
	return databaseConflict{err: err}
}
