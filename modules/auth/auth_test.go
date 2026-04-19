package auth

import "testing"

func TestCheck(t *testing.T) {
	if !Check("ok") {
		t.Fatal("expected ok")
	}
	if Check("bad") {
		t.Fatal("expected false")
	}
}
