package store

import "errors"

var ErrResourcesExhausted = errors.New("moderation resources exhausted")

type ResourcePool struct{ Open, Peak, Limit int }

func (p *ResourcePool) Acquire() error {
	p.Open++
	if p.Open > p.Peak {
		p.Peak = p.Open
	}
	if p.Open > p.Limit {
		return ErrResourcesExhausted
	}
	return nil
}
func (p *ResourcePool) Release() {
	if p.Open > 0 {
		p.Open--
	}
}

type BatchTransaction struct{ Committed bool }

func (tx *BatchTransaction) Commit() error   { tx.Committed = true; return nil }
func (tx *BatchTransaction) Rollback() error { tx.Committed = true; return nil }
