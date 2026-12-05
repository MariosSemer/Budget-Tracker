package budget

import (
	"context"
	"fmt"
	"time"
)

// AddValidation checks req's fields and that the balance allows it.
func AddValidation(ctx context.Context, s Service, req *Transaction, today time.Time) error {
	if err := req.Validate(today); err != nil {
		return err
	}

	balance, err := Balance(ctx, s)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrStorage, err)
	}

	if kind, _ := req.Category.Kind(); kind == Expense && req.Amount > balance {
		return ErrInsufficientBalance
	}

	return nil
}
