package service

import (
	"commentmod/internal/model"
	"commentmod/internal/store"
	"context"
	"sync"
	"time"
)

type ContextClient struct {
	mu        sync.Mutex
	calls     int
	AfterCall chan struct{}
	once      sync.Once
}

func (c *ContextClient) Call(ctx context.Context) {
	c.mu.Lock()
	c.calls++
	c.mu.Unlock()
	c.once.Do(func() { close(c.AfterCall) })
	select {
	case <-time.After(time.Millisecond):
	case <-ctx.Done():
	}
}

func (c *ContextClient) Calls() int { c.mu.Lock(); defer c.mu.Unlock(); return c.calls }

func ProcessContextRequest(req model.ContextRequest, contexts *store.RequestContextStore, client *ContextClient) error {
	ctx := contexts.Context(req)
	for i := 0; i < 4; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		client.Call(req.DownstreamContext)
	}
	return nil
}
