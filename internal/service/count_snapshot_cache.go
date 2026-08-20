package service

import "commentmod/internal/model"

type CountSnapshotCache struct{ snapshot model.CountSnapshot }

func (c *CountSnapshotCache) Put(snapshot model.CountSnapshot) { c.snapshot = snapshot }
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
