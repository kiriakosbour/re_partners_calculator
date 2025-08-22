package store

import "sync"

type PackStore interface {
	GetPackSizes() ([]int, error)
	SetPackSizes(sizes []int) error
}

type InMemoryStore struct {
	mu        sync.RWMutex
	packSizes []int
}

func NewInMemoryStore(initialSizes []int) *InMemoryStore {
	return &InMemoryStore{
		packSizes: initialSizes,
	}
}

func (s *InMemoryStore) GetPackSizes() ([]int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sizesCopy := make([]int, len(s.packSizes))
	copy(sizesCopy, s.packSizes)

	return sizesCopy, nil
}

func (s *InMemoryStore) SetPackSizes(sizes []int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packSizes = sizes
	return nil
}
