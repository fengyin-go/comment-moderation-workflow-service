package handler

import (
	"commentmod/internal/store"
	"errors"
	"testing"
)

func TestInvalidBatchClosesPipelineAndReturnsError(t *testing.T) {
	out := RunMixedModerationBatch()
	if out.TimedOut {
		t.Fatal("batch request hung after the invalid second item")
	}
	if len(out.IDs) != 1 || out.IDs[0] != "ok-1" {
		t.Fatalf("completed item was lost: %#v", out.IDs)
	}
	if !errors.Is(out.Err, store.ErrInvalidBatchItem) {
		t.Fatalf("invalid item error was lost: %v", out.Err)
	}
}
