package budget

import (
	"fmt"
	"sync"
	"time"
)

type Service struct {
	mu    sync.Mutex // makes "check, then change" one step
	store Store
}

func NewService(s Store) *Service {
	return &Service{store: s}
}

func (s *Service) Add(t Transaction, today time.Time) (Transaction, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := AddValidation(s.store, &t, today); err != nil {
		return Transaction{}, err
	}
	return s.store.Add(t), nil
}

func (s *Service) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, t := range s.store.List() {
		if t.ID == id {
			if kind, _ := t.Category.Kind(); kind == Income && t.Amount > Balance(s.store) {
				return ErrInsufficientBalance
			}
			return s.store.Delete(id)
		}
	}
	return fmt.Errorf("%w: id %d", ErrNotFound, id)
}

func (s *Service) List() []Transaction {
	return s.store.List()
}

func (s *Service) Balance() int64 {
	return Balance(s.store)
}
