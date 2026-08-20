package handler

import (
	"commentmod/internal/model"
	"commentmod/internal/service"
	"commentmod/internal/store"
)

type ResourceBatchOutcome struct {
	Err       error
	Peak      int
	Committed bool
	Audit     []string
}

func RunResourceBatchFlow() ResourceBatchOutcome {
	pool := &store.ResourcePool{Limit: 2}
	tx := &store.BatchTransaction{}
	audit := &model.BatchAudit{}
	err := service.ProcessResourceBatch([]bool{true, true, true, false}, pool, tx, audit)
	// 审计结果由 ProcessResourceBatch 根据处理结果记录；此处不再无条件覆盖成 success。
	return ResourceBatchOutcome{Err: err, Peak: pool.Peak, Committed: tx.Committed, Audit: append([]string(nil), audit.States...)}
}
