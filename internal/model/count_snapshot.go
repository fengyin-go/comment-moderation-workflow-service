package model

type CountSnapshot struct{ Values []int }

func NewCountSnapshot(values []int) CountSnapshot { return CountSnapshot{Values: values} }
func (s CountSnapshot) Clone() CountSnapshot      { return s }
