package model

type CountSnapshot struct{ Values []int }

// NewCountSnapshot 拷贝传入切片，确保快照与调用方底层数组互不影响，
// 避免后台更新计数时旧快照被连带修改（跨请求污染）。
func NewCountSnapshot(values []int) CountSnapshot {
	cp := make([]int, len(values))
	copy(cp, values)
	return CountSnapshot{Values: cp}
}

// Clone 返回一份独立拷贝，对返回值的修改不会影响原快照。
func (s CountSnapshot) Clone() CountSnapshot {
	cp := make([]int, len(s.Values))
	copy(cp, s.Values)
	return CountSnapshot{Values: cp}
}
