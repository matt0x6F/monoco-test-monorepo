// Package auth is an independent module that does not depend on storage or api.
// It's here to verify that cascade propagation leaves untouched modules alone.
package auth

// Check is a stub.
func Check(token string) bool {
	return token == "ok"
}
