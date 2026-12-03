---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

The tests cover signature verification using an independent fixture from the Rust port. They check exact five-minute boundaries in both directions, a body changed only by whitespace, rotated signatures, wrong secrets, malformed headers, timestamp overflow and explicit verification disabling.

Native Laravel application tests send signed HTTP requests to bare routes, query an isolated SQLite database and run both processing stages through the serialized database queue and `queue:work`. They verify default and named secrets, provider-scoped duplicate lookup, body/query ID precedence, default job selection, typed events, listener failures and corrected-call replay.

A custom model test uses its own table, duplicate lookup, payload adapter and exception storage. It replaces the signature policy, profile, response, first-stage job and per-event job, then executes the real worker and replay. The call stays the custom type throughout. No live Stripe account is required.

MySQL and PostgreSQL are not exercised by the SQLite suite. Applications using those servers should run the same scenarios against their selected driver. Test real Stripe delivery with the Stripe CLI and its own signing secret, then inspect the stored payload and your application's job effects.
