package handler

import (
	"commentmod/internal/service"
	"commentmod/internal/store"
	"sync"
)

type CountSnapshotOutcome struct{ Cached, Stored, Delivered int }

func RunCountSnapshotFlow() CountSnapshotOutcome {
	source := []int{1, 2}
	counts := store.NewCountSnapshotStore(source)
	snapshot := counts.Snapshot()
	cache := &service.CountSnapshotCache{}
	cache.Put(snapshot)
	source[1] = 20
	snapshot.Values[1] = 30
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); <-start; counts.Update(0, 10) }()
	go func() { defer wg.Done(); <-start; _ = cache.Sum() }()
	close(start)
	wg.Wait()
	cached := cache.Sum()
	stored := service.SumCountSnapshot(counts.Snapshot())
	// 接口应交付缓存中那份稳定的旧快照，而不是读取实时存储导致数值跳变。
	return CountSnapshotOutcome{Cached: cached, Stored: stored, Delivered: cached}
}
