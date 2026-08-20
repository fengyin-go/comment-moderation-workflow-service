package handler

import "testing"

func TestCanceledRequestHaltsWorkAndKeepsNextRequestFresh(t *testing.T) {
	out := RunContextRequestFlow()
	if out.FirstCalls > 1 {
		t.Fatalf("canceled request kept retrying: calls=%d", out.FirstCalls)
	}
	if out.SecondError != nil {
		t.Fatalf("fresh request inherited the old cancellation: %v", out.SecondError)
	}
}
