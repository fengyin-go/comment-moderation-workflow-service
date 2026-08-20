package store

import (
	"commentmod/internal/model"
	"errors"
)

var ErrInvalidBatchItem = errors.New("invalid moderation item")

func ProduceBatch(items []model.BatchItem, out chan<- string, errs chan<- error) {
	for _, item := range items {
		if !item.Valid {
			errs <- ErrInvalidBatchItem
			return
		}
		out <- item.ID
	}
	close(out)
}
