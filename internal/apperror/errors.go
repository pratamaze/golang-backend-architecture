// Package apperror defines errors shared across application layers.
package apperror

import (
	"errors"
	"fmt"
)

// Kind classifies an application error without exposing infrastructure details.
type Kind string

const (
	Invalid  Kind = "invalid"
	NotFound Kind = "not_found"
	Conflict Kind = "conflict"
	Internal Kind = "internal"
)

var (
	ErrInvalid  = errors.New("invalid input")
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInternal = errors.New("internal error")
)

// Error carries an application error kind and its underlying cause.
type Error struct {
	Kind Kind
	Err  error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return string(e.Kind)
	}

	return fmt.Sprintf("%s: %v", e.Kind, e.Err)
}

// Unwrap exposes the underlying error for errors.Is and errors.As.
func (e *Error) Unwrap() error {
	return e.Err
}

// Is makes error kinds compatible with errors.Is.
func (e *Error) Is(target error) bool {
	return target == errorForKind(e.Kind)
}

// New creates an application error of kind that wraps err.
func New(kind Kind, err error) error {
	return &Error{Kind: kind, Err: err}
}

// IsKind reports whether err is an application error with kind.
func IsKind(err error, kind Kind) bool {
	return errors.Is(err, errorForKind(kind))
}

func errorForKind(kind Kind) error {
	switch kind {
	case Invalid:
		return ErrInvalid
	case NotFound:
		return ErrNotFound
	case Conflict:
		return ErrConflict
	default:
		return ErrInternal
	}
}
