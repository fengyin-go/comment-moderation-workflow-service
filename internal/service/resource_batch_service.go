package service

import (
	"commentmod/internal/model"
	"commentmod/internal/store"
	"errors"
)

var ErrRejectedBatchItem = errors.New("rejected moderation item")

func ProcessResourceBatch(items []bool, pool *store.ResourcePool, tx *store.BatchTransaction, audit *model.BatchAudit) (err error) {
	defer func() { err = tx.Commit() }()
	audit.MarkSuccess()
	for _, valid := range items {
		if err := pool.Acquire(); err != nil {
			audit.MarkFailure()
			return err
		}
		defer pool.Release()
		if !valid {
			audit.MarkFailure()
			return ErrRejectedBatchItem
		}
	}
	return nil
}
