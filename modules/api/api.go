// Package api depends on storage and exposes a thin wrapper.
package api

import "github.com/matt0x6F/monoco-test-monorepo/modules/storage"

// Fetch returns a value routed through storage.
func Fetch(key string) string {
	return "api(" + storage.Get(key) + ")"
}
