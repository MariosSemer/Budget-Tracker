package budget

import "time"

// AddValidation checks req's fields and that the balance allows it.
func AddValidation(s Store, req *Transaction, today time.Time) error {
	if err := req.Validate(today); err != nil {
		return err
	}

	if kind, _ := req.Category.Kind(); kind == Expense && req.Amount > Balance(s) {
		return ErrInsufficientBalance
	}

	return nil
}
