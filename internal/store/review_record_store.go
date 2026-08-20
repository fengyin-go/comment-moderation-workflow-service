package store

import (
	"commentmod/internal/model"
)

func (s *MemoryStore) CreateReviewRecord(r *model.ReviewRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reviewRecords[r.ID] = r
	return nil
}

func (s *MemoryStore) GetReviewRecord(id string) (*model.ReviewRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.reviewRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListReviewRecords() []*model.ReviewRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ReviewRecord, 0, len(s.reviewRecords))
	for _, r := range s.reviewRecords {
		list = append(list, r)
	}
	return list
}
