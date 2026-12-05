package budget

import "errors"

var (
	// validation
	ErrUnknownCategory    = errors.New("unknown category")
	ErrInvalidAmount      = errors.New("amount must be positive")
	ErrFutureDate         = errors.New("date cannot be in the future")
	ErrDescriptionTooLong = errors.New("description must be at most 100 characters")

	// business rules
	ErrInsufficientBalance = errors.New("balance cannot go negative")

	// lookup
	ErrNotFound = errors.New("transaction not found")
)
