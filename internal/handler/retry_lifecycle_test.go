package handler

import (
	"context"
	"testing"
	"time"
)

func TestDeadlineStopsRetriesAndShutdown(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Millisecond)
	defer cancel()
	out := RunRetryLifecycle(ctx)
	if out.AfterDeadline != out.AtDeadline {
		t.Fatalf("retries continued after response deadline: before=%d after=%d", out.AtDeadline, out.AfterDeadline)
	}
	if out.ShutdownError != nil {
		t.Fatalf("shutdown waited on canceled request work: %v", out.ShutdownError)
	}
}
