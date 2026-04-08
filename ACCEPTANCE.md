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

## Multi-host checks
- `redfish-list-hosts` tool enumerates all configured BMC endpoints.
- Tools accept optional `host_id` parameter to target specific BMC.
- Unknown `host_id` values are rejected with a clear error.
- Default host is used when `host_id` is omitted.

## Live client checks
- Session-based authentication: creates session on first request, reuses token, closes on shutdown.
- Retry with exponential backoff on transient GET failures (429, 502, 503, 504, 408).
- Mutation operations (POST/PATCH/PUT/DELETE) are never retried.
- Multipart HTTP push update sends firmware image as multipart/form-data.

## Protocol guard checks
- `ValidateResetType` rejects reset types not in BMC's `AllowableValues`.
- `ValidateApplyTime` rejects apply-time values not supported by the update service.
- `ValidateActionTarget` rejects URIs that don't point to valid Redfish paths.
- `ExtractAllowableValues` parses `AllowableValues` from Redfish responses.

## Advanced tool checks
- `redfish-raw-request` requires `raw` in action allowlist.
- Only whitelisted HTTP methods are accepted (GET/POST/PATCH/PUT/DELETE).
- Raw requests are audit-logged.

## Client backends
- Mock client: deterministic fixtures for CI.
- Live HTTP client: session auth, retry/backoff, multipart push.
- Gofish client: gofish-backed reads and resets for core resources.
