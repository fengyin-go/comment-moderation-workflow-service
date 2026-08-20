package model

import "context"

type ModerationTask struct {
	Context context.Context
}

func NewModerationTask(context.Context) ModerationTask {
	return ModerationTask{Context: context.Background()}
}
