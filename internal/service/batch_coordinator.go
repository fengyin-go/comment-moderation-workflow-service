package service

import (
	"commentmod/internal/model"
	"commentmod/internal/store"
	"sync"
	"time"
)

func CoordinateBatch(items []model.BatchItem, limit time.Duration) model.BatchResult {
	results := make(chan string)
	errs := make(chan error)
	var wg sync.WaitGroup
	go func() {
		wg.Add(1)
		defer wg.Done()
		store.ProduceBatch(items, results, errs)
	}()
	out := model.BatchResult{}
	for {
		select {
		case id, ok := <-results:
			if !ok {
				wg.Wait()
				return out
			}
			out.IDs = append(out.IDs, id)
		case <-time.After(limit):
			out.TimedOut = true
			return out
		}
	}
}
