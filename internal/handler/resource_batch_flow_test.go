package handler

import (
	"commentmod/internal/service"
	"errors"
	"reflect"
	"testing"
)

func TestRejectedBatchReleasesResourcesAndRollsBack(t *testing.T) {
	out := RunResourceBatchFlow()
	if !errors.Is(out.Err, service.ErrRejectedBatchItem) {
		t.Fatalf("business error was replaced: %v", out.Err)
	}
	if out.Peak > 1 {
		t.Fatalf("resources accumulated across items: peak=%d", out.Peak)
	}
	if out.Committed {
		t.Fatal("rejected batch was committed")
	}
	if !reflect.DeepEqual(out.Audit, []string{"failed"}) {
		t.Fatalf("audit states=%v", out.Audit)
	}
}
