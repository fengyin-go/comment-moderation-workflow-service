package store

import (
	"commentmod/internal/model"
)

func (s *MemoryStore) CreateVote(v *model.CommentVote) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.votes {
		if exist.CommentID == v.CommentID && exist.UserID == v.UserID {
			return ErrConflict
		}
	}
	s.votes[v.ID] = v
	return nil
}

func (s *MemoryStore) GetVoteByUser(commentID, userID string) (*model.CommentVote, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, v := range s.votes {
		if v.CommentID == commentID && v.UserID == userID {
			return v, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListVotes() []*model.CommentVote {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CommentVote, 0, len(s.votes))
	for _, v := range s.votes {
		list = append(list, v)
	}
	return list
}

func (s *MemoryStore) UpdateVote(v *model.CommentVote) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.votes[v.ID]; !ok {
		return ErrNotFound
	}
	s.votes[v.ID] = v
	return nil
}

func (s *MemoryStore) DeleteVote(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.votes[id]; !ok {
		return ErrNotFound
	}
	delete(s.votes, id)
	return nil
}
