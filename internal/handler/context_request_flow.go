package handler

import (
	"commentmod/internal/model"
	"commentmod/internal/service"
	"commentmod/internal/store"
	"context"
)

type ContextRequestOutcome struct {
	FirstCalls  int
	SecondError error
}

func RunContextRequestFlow() ContextRequestOutcome {
	contexts := &store.RequestContextStore{}
	client := &service.ContextClient{AfterCall: make(chan struct{})}
	firstCtx, cancelFirst := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		_ = service.ProcessContextRequest(model.NewContextRequest(firstCtx, "first"), contexts, client)
		close(done)
	}()
	<-client.AfterCall
	cancelFirst()
	<-done
	firstCalls := client.Calls()
	secondCtx, cancelSecond := context.WithCancel(context.Background())
	defer cancelSecond()
	err := service.ProcessContextRequest(model.NewContextRequest(secondCtx, "second"), contexts, client)
	return ContextRequestOutcome{FirstCalls: firstCalls, SecondError: err}
}
