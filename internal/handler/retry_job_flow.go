package handler

import (
	"commentmod/internal/model"
	"commentmod/internal/service"
	"commentmod/internal/store"
)

type RetryJobOutcome struct {
	Effects                  int
	DetailStatus, ListStatus string
}

func RunRetryJobFlow() RetryJobOutcome {
	cache := store.NewRetryJobCache()
	processor := service.NewRetryJobProcessor(cache)
	first := &model.RetryJob{ID: "moderation-42", Version: 1, Status: "processing"}
	processor.Execute(*first)
	retry := model.RetryJob{ID: first.ID, Version: 2, Status: "succeeded"}
	processor.Execute(retry)
	detail := cache.Get(first.ID).Status
	processor.DelayedUpdate(first, "processing")
	return RetryJobOutcome{Effects: processor.EffectCount(first.ID), DetailStatus: detail, ListStatus: cache.Get(first.ID).Status}
}
