// This module is intentionally OUTSIDE the go.work workspace.
// Its purpose is to validate that monoco-produced tags are resolvable
// via normal `go get` — i.e. behavior as an external consumer would see it.
//
// The `require` below starts at v0.0.0... (unresolvable) and is rewritten
// by the integration test harness to point at the version monoco just
// produced, then `go build` is run in this directory.

module github.com/matt0x6F/monoco-test-monorepo/consumer

go 1.22

require github.com/matt0x6F/monoco-test-monorepo/modules/api v0.0.0-00010101000000-000000000000
