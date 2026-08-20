package service

import (
	"commentmod/internal/model"
	"commentmod/internal/store"
	"context"
	"sync"
	"time"
)

type RetryDispatcher struct {
	counter *store.RetryCounter
	stop    chan struct{}
	wg      sync.WaitGroup
}

func NewRetryDispatcher(counter *store.RetryCounter) *RetryDispatcher {
	return &RetryDispatcher{counter: counter, stop: make(chan struct{})}
}

func (d *RetryDispatcher) Start(task model.ModerationTask) {
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				d.counter.Record(task.Context)
			case <-d.stop:
				time.Sleep(30 * time.Millisecond)
				return
			}
		}
	}()
}

func (d *RetryDispatcher) Shutdown(ctx context.Context) error {
	close(d.stop)
	done := make(chan struct{})
	go func() { d.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
