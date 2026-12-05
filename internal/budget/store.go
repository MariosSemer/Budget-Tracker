package budget

// Store is what the domain needs from storage.
type Store interface {
	Add(t Transaction) Transaction
	List() []Transaction
	Delete(id int64) error
}
