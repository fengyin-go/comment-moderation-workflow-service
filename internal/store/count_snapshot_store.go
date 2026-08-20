package store

import (
	"commentmod/internal/model"
	"sync"
)

type CountSnapshotStore struct {
	mu     sync.RWMutex
	values []int
}

func NewCountSnapshotStore(values []int) *CountSnapshotStore {
	return &CountSnapshotStore{values: values}
}

func (s *CountSnapshotStore) Snapshot() model.CountSnapshot {
	return model.NewCountSnapshot(s.values)
}

func (s *CountSnapshotStore) Update(index, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[index] = value
}
