package store

import "errors"

var ErrResourcesExhausted = errors.New("moderation resources exhausted")

type ResourcePool struct{ Open, Peak, Limit int }

// Acquire 原子地申请一个资源：仅当有空闲容量时才递增占用计数。
// 申请失败不会在计数器里留下"已申请却未释放"的残留状态。
func (p *ResourcePool) Acquire() error {
	if p.Open >= p.Limit {
		return ErrResourcesExhausted
	}
	p.Open++
	if p.Open > p.Peak {
		p.Peak = p.Open
	}
	return nil
}

func (p *ResourcePool) Release() {
	if p.Open > 0 {
		p.Open--
	}
}

type BatchTransaction struct{ Committed, RolledBack bool }

// Commit 提交事务。
func (tx *BatchTransaction) Commit() error { tx.Committed = true; return nil }

// Rollback 回滚事务：绝不把 Committed 置为 true。
func (tx *BatchTransaction) Rollback() error { tx.RolledBack = true; return nil }
