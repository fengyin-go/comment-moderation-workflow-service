package model

type PublishAttempt struct {
	Key       string
	Committed bool
	Err       error
}

func (a PublishAttempt) FinalError(rollbackErr error) error {
	return rollbackErr
}
