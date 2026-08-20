package store

import (
	"commentmod/internal/model"
	"sync"
)

type CountSnapshotStore struct {
	mu     sync.RWMutex
	values []int
}

// NewCountSnapshotStore 拷贝传入切片，使存储与调用方底层数组隔离，
// 后续调用方修改原切片不会影响存储内部数据。
func NewCountSnapshotStore(values []int) *CountSnapshotStore {
	cp := make([]int, len(values))
	copy(cp, values)
	return &CountSnapshotStore{values: cp}
}

// Snapshot 在读锁保护下返回一份独立拷贝，
// 既避免与 Update 并发读取触发竞态，也保证返回的快照不受后续更新影响。
func (s *CountSnapshotStore) Snapshot() model.CountSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.NewCountSnapshot(s.values)
}

func (s *CountSnapshotStore) Update(index, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[index] = value
}
