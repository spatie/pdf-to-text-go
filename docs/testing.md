---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` and `staticcheck ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Install Staticcheck with `go install honnef.co/go/tools/cmd/staticcheck@latest` if needed. Format code with `gofmt -w .`.

Install `pdftotext` first. Tests exercise the real converter with the original PHP fixtures and the Rust port's encrypted fixture. They cover page selection, layout, passwords, custom binaries and process hooks, paths containing quotes and spaces, invalid input, converter failures, concurrent reuse, context cancellation, timeouts and exact output trimming. Self-hosted Go test processes exercise large output and timeout behavior without Python or shell dependencies.
