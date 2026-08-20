package service

import (
	"commentmod/internal/model"
	"commentmod/internal/store"
	"errors"
)

var ErrRejectedBatchItem = errors.New("rejected moderation item")

// ProcessResourceBatch 逐条审核一批内容。
//
// 每条审核独占资源：获取后立即处理并在本轮结束前释放，
// 不跨条目累积，避免前几条把池子占满、真正不合格的那条还没轮到就报资源耗尽。
// 遇到不合格项或资源耗尽时：立即释放本条占用、回滚事务、审计记失败，
// 并保留原始业务错误（拒绝原因或资源耗尽原因）原样向上抛出。
func ProcessResourceBatch(items []bool, pool *store.ResourcePool, tx *store.BatchTransaction, audit *model.BatchAudit) (err error) {
	for _, valid := range items {
		if err := pool.Acquire(); err != nil {
			// 资源耗尽：Acquire 原子失败，无需 Release；回滚并记失败，保留原始错误。
			audit.MarkFailure()
			_ = tx.Rollback()
			return err
		}
		if !valid {
			// 不合格项：先释放本条已占用资源，再回滚并记失败，保留拒绝原因。
			pool.Release()
			audit.MarkFailure()
			_ = tx.Rollback()
			return ErrRejectedBatchItem
		}
		pool.Release()
	}
	audit.MarkSuccess()
	return tx.Commit()
}
