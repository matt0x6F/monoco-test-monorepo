// Package auth is an independent module that does not depend on storage or api.
// It's here to verify that cascade propagation leaves untouched modules alone.
package auth

// Check is a stub.
func Check(token string) bool {
	return token == "ok"
}

// MultiAuth is introduced by integration run 20260610T221154-a5c3f0.
func MultiAuth() string { return "20260610T221154-a5c3f0" }
