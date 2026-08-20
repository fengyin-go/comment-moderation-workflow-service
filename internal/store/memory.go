package store

import (
	"sync"

	"commentmod/internal/model"
)

// MemoryStore 基于内存 map 的 Store 实现，线程安全。
type MemoryStore struct {
	mu            sync.RWMutex
	contents      map[string]*model.Content
	comments      map[string]*model.Comment
	rules         map[string]*model.Rule
	reviewRecords map[string]*model.ReviewRecord
	reports       map[string]*model.Report
	votes         map[string]*model.CommentVote
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		contents:      make(map[string]*model.Content),
		comments:      make(map[string]*model.Comment),
		rules:         make(map[string]*model.Rule),
		reviewRecords: make(map[string]*model.ReviewRecord),
		reports:       make(map[string]*model.Report),
		votes:         make(map[string]*model.CommentVote),
	}
}

var _ Store = (*MemoryStore)(nil)
