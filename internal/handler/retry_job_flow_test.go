package handler

import "testing"

func TestRetryKeepsSuccessfulTerminalStateAndSingleEffect(t *testing.T) {
	out := RunRetryJobFlow()
	if out.Effects != 1 {
		t.Fatalf("moderation side effect ran %d times", out.Effects)
	}
	if out.DetailStatus != "succeeded" || out.ListStatus != "succeeded" {
		t.Fatalf("detail/list disagree after delayed callback: detail=%s list=%s", out.DetailStatus, out.ListStatus)
	}
}
