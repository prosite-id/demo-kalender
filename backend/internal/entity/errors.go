package entity

import "errors"

var (
	// ErrNotFound reports that the event does not exist.
	ErrNotFound = errors.New("event not found")
	// ErrInvalid is matched by every InvalidError, so callers can test the category with errors.Is.
	ErrInvalid = errors.New("invalid input")
)

// InvalidError is a rule violation. Message is a sentence for the user, in Indonesian, because the client shows it as is.
type InvalidError struct {
	Message string
}

// Error returns the user-facing sentence.
func (e InvalidError) Error() string { return e.Message }

// Is makes errors.Is(err, ErrInvalid) true for every InvalidError.
func (e InvalidError) Is(target error) bool { return target == ErrInvalid }
