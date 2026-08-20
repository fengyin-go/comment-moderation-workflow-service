package store

import (
	"context"
	"sync/atomic"
)

type RetryCounter struct{ calls atomic.Int64 }

func (c *RetryCounter) Record(context.Context) bool {
	c.calls.Add(1)
	return true
}

func (c *RetryCounter) Calls() int64 { return c.calls.Load() }
