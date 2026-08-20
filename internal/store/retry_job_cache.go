package store

import (
	"commentmod/internal/model"
	"sync"
)

type RetryJobCache struct {
	mu   sync.Mutex
	jobs map[string]*model.RetryJob
}

func NewRetryJobCache() *RetryJobCache { return &RetryJobCache{jobs: make(map[string]*model.RetryJob)} }

func (c *RetryJobCache) Put(job *model.RetryJob) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.jobs[job.ID] = job
}

func (c *RetryJobCache) Get(id string) *model.RetryJob {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.jobs[id]
}
