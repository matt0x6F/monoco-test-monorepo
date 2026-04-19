package storage

import "testing"

func TestGet(t *testing.T) {
	if got := Get("k"); got != "storage:k" {
		t.Fatalf("Get: got %q", got)
	}
}
