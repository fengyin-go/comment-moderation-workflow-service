package handler

import "testing"

func TestGatewayErrorsDriveRetryWithoutPartialWrites(t *testing.T) {
	out := RunGatewayRetryFlows()
	if out.Rejected.Status != 422 || out.Rejected.Calls != 1 || out.Rejected.Writes != 0 {
		t.Fatalf("business rejection was retried or committed: %+v", out.Rejected)
	}
	if out.Temporary.Status != 200 || out.Temporary.Calls != 2 || out.Temporary.Writes != 1 {
		t.Fatalf("temporary retry left duplicate writes: %+v", out.Temporary)
	}
}
