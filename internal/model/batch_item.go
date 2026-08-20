package model

type BatchItem struct {
	ID    string
	Valid bool
}

type BatchResult struct {
	IDs      []string
	Err      error
	TimedOut bool
}
