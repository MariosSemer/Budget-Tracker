package budget

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

// Service is what the domain needs from storage.
type Service interface {
	Add(ctx context.Context, t Transaction) (Transaction, error)
	List(ctx context.Context) ([]Transaction, error)
	Delete(ctx context.Context, id int64) error
}

type Store struct {
	mu           sync.RWMutex
	transactions map[int64]Transaction
	nextID       int64
}

func New() *Store {
	return &Store{
		transactions: make(map[int64]Transaction),
		nextID:       1,
	}
}

func (s *Store) Add(ctx context.Context, t Transaction) (Transaction, error) {
	if err := ctx.Err(); err != nil {
		return Transaction{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	t.ID = s.nextID
	s.nextID++
	s.transactions[t.ID] = t
	return t, nil
}

func (s *Store) List(ctx context.Context) ([]Transaction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]Transaction, 0, len(s.transactions))
	for _, t := range s.transactions {
		list = append(list, t)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list, nil
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.transactions[id]; !ok {
		return fmt.Errorf("%w: id %d", ErrNotFound, id)
	}
	delete(s.transactions, id)
	return nil
}
