package service

import (
	"commentmod/internal/model"
	"commentmod/internal/store"
)

type RetryJobProcessor struct {
	cache   *store.RetryJobCache
	effects map[string]int
}

func NewRetryJobProcessor(cache *store.RetryJobCache) *RetryJobProcessor {
	return &RetryJobProcessor{cache: cache, effects: make(map[string]int)}
}

func (p *RetryJobProcessor) Execute(job model.RetryJob) {
	key := job.ID + "-attempt"
	p.effects[key]++
	p.cache.Put(&job)
}

func (p *RetryJobProcessor) EffectCount(id string) int { return p.effects[id+"-attempt"] }

func (p *RetryJobProcessor) DelayedUpdate(job *model.RetryJob, status string) {
	updated := job.WithStatus(status)
	p.cache.Put(&updated)
}
