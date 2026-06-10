// Package storage is the leaf module in the test monorepo.
package storage

// Get returns a stub value. The test harness may rewrite this file to
// introduce new exported symbols that exercise the cascade.
func Get(key string) string {
	return "storage:" + key
}

// MultiStorage is introduced by integration run 20260610T221154-a5c3f0.
func MultiStorage() string { return "20260610T221154-a5c3f0" }
