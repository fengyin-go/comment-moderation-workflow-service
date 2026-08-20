package handler

import "testing"

func TestCachedModerationSnapshotSurvivesConcurrentUpdate(t *testing.T) {
	out := RunCountSnapshotFlow()
	if out.Cached != 3 {
		t.Fatalf("cached moderation snapshot changed: %d", out.Cached)
	}
	if out.Stored != 12 {
		t.Fatalf("store snapshot inherited caller mutations: %d", out.Stored)
	}
	if out.Delivered != 3 {
		t.Fatalf("response used the live store instead of cached snapshot: %d", out.Delivered)
	}
}
