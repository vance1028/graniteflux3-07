package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrConflict          = errors.New("conflict")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrCapacityExceeded  = errors.New("capacity exceeded")
	ErrExpired           = errors.New("sample expired")
	ErrIdempotency       = errors.New("idempotency key conflict")
)

func DatabaseConflict(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("database constraint: %v", err)
}
