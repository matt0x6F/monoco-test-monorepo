package api

import "testing"

func TestFetch(t *testing.T) {
	if got := Fetch("k"); got != "api(storage:k)" {
		t.Fatalf("Fetch: got %q", got)
	}
}
