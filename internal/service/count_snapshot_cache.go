package service

import "commentmod/internal/model"

type CountSnapshotCache struct{ snapshot model.CountSnapshot }

// Put 拷贝传入快照后存入缓存，使缓存与外部持有的快照互不影响，
// 避免外部修改或后台计数更新连带污染已缓存的旧快照。
func (c *CountSnapshotCache) Put(snapshot model.CountSnapshot) { c.snapshot = snapshot.Clone() }
func (c *CountSnapshotCache) Sum() int {
	total := 0
	for _, value := range c.snapshot.Values {
		total += value
	}
	return total
}

func SumCountSnapshot(snapshot model.CountSnapshot) int {
	total := 0
	for _, value := range snapshot.Values {
		total += value
	}
	return total
}
