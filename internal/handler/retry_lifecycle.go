package handler

import (
	"commentmod/internal/model"
	"commentmod/internal/service"
	"commentmod/internal/store"
	"context"
	"time"
)

type RetryLifecycleOutcome struct {
	AtDeadline    int64
	AfterDeadline int64
	ShutdownError error
}

func RunRetryLifecycle(ctx context.Context) RetryLifecycleOutcome {
	counter := &store.RetryCounter{}
	dispatcher := service.NewRetryDispatcher(counter)
	dispatcher.Start(model.NewModerationTask(context.Background()))
	<-ctx.Done()
	out := RetryLifecycleOutcome{AtDeadline: counter.Calls()}
	time.Sleep(8 * time.Millisecond)
	out.AfterDeadline = counter.Calls()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	out.ShutdownError = dispatcher.Shutdown(shutdownCtx)
	return out
}
