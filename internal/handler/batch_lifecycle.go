package handler

import (
	"commentmod/internal/model"
	"commentmod/internal/service"
	"time"
)

func RunMixedModerationBatch() model.BatchResult {
	items := []model.BatchItem{{ID: "ok-1", Valid: true}, {ID: "bad-2", Valid: false}}
	return service.CoordinateBatch(items, 15*time.Millisecond)
}
