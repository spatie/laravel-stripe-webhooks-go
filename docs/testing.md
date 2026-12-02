---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

The current tests cover signature verification using an independent fixture from the Rust port. They check exact five-minute boundaries in both directions, a body changed only by whitespace, rotated signatures, wrong secrets, malformed headers, timestamp overflow and explicit verification disabling.

Storage, route, custom model/profile and serialized-worker tests will be added when Webhook Client Go v0.1.0 is available. No live Stripe account is required for the package tests.
