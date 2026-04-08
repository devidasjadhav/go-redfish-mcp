# Acceptance Checklist

## Completed verification
- `go test ./...`
- `go test -tags integration ./...`
- `go test -race ./...`
- `go vet ./...`

## Runtime checks
- Mock mode startup path is implemented in `main.go`.
- Read-only operations are always available.
- Mutating operations are rejected by default policy.
- Mutating operations succeed when policy is enabled.
- Streamable transport serves `/health`.
