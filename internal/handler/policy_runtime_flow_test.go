package handler

import "testing"

func TestDefaultPolicyRejectsBlankAndKeepsCounters(t *testing.T) {
	out := RunDefaultPolicyFlow()
	if out.BlankAccepted {
		t.Fatal("blank comment passed the default validator")
	}
	if out.UpdatePanicked || out.Recorded != 1 {
		t.Fatalf("default policy update is unusable: panic=%v recorded=%d", out.UpdatePanicked, out.Recorded)
	}
}
