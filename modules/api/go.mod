module github.com/matt0x6F/monoco-test-monorepo/modules/api

go 1.22

require github.com/matt0x6F/monoco-test-monorepo/modules/storage v0.0.0-00010101000000-000000000000

replace github.com/matt0x6F/monoco-test-monorepo/modules/storage => ../storage

replace github.com/matt0x6F/monoco-test-monorepo/modules/auth => ../auth
