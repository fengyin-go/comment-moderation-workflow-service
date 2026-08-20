package model

type RetryJob struct {
	ID      string
	Version int
	Status  string
}

func (j RetryJob) WithStatus(status string) RetryJob {
	j.Status = status
	return j
}
