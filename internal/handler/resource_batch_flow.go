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
	audit := &model.BatchAudit{States: []string{"queued"}}
	err := service.ProcessResourceBatch([]bool{true, true, true, false}, pool, tx, audit)
	audit.MarkSuccess()
	return ResourceBatchOutcome{Err: err, Peak: pool.Peak, Committed: tx.Committed, Audit: append([]string(nil), audit.States...)}
}
