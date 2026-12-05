package memory

// import (
// 	"context"
// 	"fmt"
// 	"sort"
// 	"sync"

// 	"budgettracker/internal/budget" // use the module name from go.mod
// )

// // Compile-time check that Store satisfies budget.Store.
// var _ budget.Service = (*Store)(nil)

// type Store struct {
// 	mu           sync.RWMutex
// 	transactions map[int64]budget.Transaction
// 	nextID       int64
// }

// func New() *Store {
// 	return &Store{
// 		transactions: make(map[int64]budget.Transaction),
// 		nextID:       1,
// 	}
// }

// func (s *Store) Add(ctx context.Context, t budget.Transaction) budget.Transaction {
// 	s.mu.Lock()
// 	defer s.mu.Unlock()

// 	t.ID = s.nextID
// 	s.nextID++
// 	s.transactions[t.ID] = t
// 	return t
// }

// func (s *Store) List(ctx context.Context) []budget.Transaction {
// 	s.mu.RLock()
// 	defer s.mu.RUnlock()

// 	list := make([]budget.Transaction, 0, len(s.transactions))
// 	for _, t := range s.transactions {
// 		list = append(list, t)
// 	}
// 	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
// 	return list
// }

// func (s *Store) Delete(ctx context.Context, id int64) error {
// 	s.mu.Lock()
// 	defer s.mu.Unlock()

// 	if _, ok := s.transactions[id]; !ok {
// 		return fmt.Errorf("%w: id %d", budget.ErrNotFound, id)
// 	}
// 	delete(s.transactions, id)
// 	return nil
// }
