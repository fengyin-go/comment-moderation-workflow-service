package service

import (
	"commentmod/internal/config"
	"commentmod/internal/store"
	"commentmod/pkg/logger"
)

// Service 聚合业务逻辑，依赖 store 接口与日志、配置。
type Service struct {
	store store.Store
	log   *logger.Logger
	cfg   *config.Config
}

func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg}
}

// paginate 通用分页截取。
func paginate[T any](list []T, page, size int) ([]T, int, error) {
	total := len(list)
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	start := (page - 1) * size
	if start >= total {
		return []T{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return list[start:end], total, nil
}
