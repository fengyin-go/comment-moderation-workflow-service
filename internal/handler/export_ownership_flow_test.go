package handler

import "testing"

func TestQueuedExportAndCacheKeepFirstBatch(t *testing.T) {
	out := RunExportOwnershipFlow()
	if out.Cached != "first" {
		t.Fatalf("first cached batch changed to %q", out.Cached)
	}
	if out.Exported != "first" {
		t.Fatalf("deferred first export changed to %q", out.Exported)
	}
}
