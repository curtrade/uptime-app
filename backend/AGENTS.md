# Backend Guidelines

## Structure

This directory is the `uptime-app/backend` Go module. `cmd/server/main.go` is the server entry point and currently contains an empty `main` function.

## Development and Testing

Run these commands from `backend/`:

- `go run ./cmd/server` runs the server entry point.
- `go build ./...` builds all Go packages.
- `go test ./...` runs Go package tests.

Add tests next to their packages using the `*_test.go` naming convention. No tests or coverage threshold are currently configured.

## Style

Format Go code with `gofmt` and follow standard Go package and exported identifier conventions.
