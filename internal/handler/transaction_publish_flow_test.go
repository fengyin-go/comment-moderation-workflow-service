package handler

import (
	"reflect"
	"testing"
)

func TestPublishRetryCommitsAndAuditsOnce(t *testing.T) {
	out := RunPublishRetryFlow()
	if out.Commits != 1 {
		t.Fatalf("unexpected commits: %d", out.Commits)
	}
	if !reflect.DeepEqual(out.Events, []string{"review-r1"}) {
		t.Fatalf("external success was published more than once: %#v", out.Events)
	}
	if !reflect.DeepEqual(out.Audit, []string{"success"}) {
		t.Fatalf("audit retained contradictory states: %#v", out.Audit)
	}
}
