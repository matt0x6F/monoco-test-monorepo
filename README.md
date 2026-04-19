# monoco-test-monorepo

Test monorepo for end-to-end validation of [monoco](https://github.com/matt0x6F/monoco).

## Layout

```
modules/
├── storage/       # leaf module
├── api/           # requires storage
└── auth/          # independent

consumer/          # NOT in go.work — external-consumer probe
                   # Integration tests rewrite its require to point at
                   # the tag monoco just produced, then `go build` it.
```

## Test runs

Integration tests in the monoco repo at `test/integration/github_test.go`
drive this repo as an external remote. Each run:

1. Clones this repo to a temp dir.
2. Creates a per-run branch `test/<YYYY-MM-DD>-<run-id>`.
3. Applies a small edit to a module.
4. Runs `monoco propagate apply` with per-run slug.
5. Pushes branch + tags to this remote.
6. From the `consumer/` module in a clean working copy, rewrites its
   `require` to the newly-produced version and runs `go build`.
7. Asserts the `go get` + build succeeds — proving monoco-produced
   tags are consumable by external Go tooling.

Tags accumulate over time (namespaced per run); they're harmless history.
