# Configuration Reference

## Required
- `redfish_endpoint` (unless `mock_mode=true`)

## Authentication
- `username`
- `password`
- `session_id`
- `session_token`
- `basic_auth` (default: `false`)

## Runtime
- `transport`: `stdio|sse|streamable` (default: `streamable`)
- `request_timeout` (default: `30s`)
- `tls_handshake_timeout` (default: `10s`)
- `reuse_connections` (default: `true`)
- `max_concurrent_requests` (default: `4`)
- `insecure_skip_verify` (default: `false`)

## Mock mode
- `mock_mode` (default: `false`)
- `mock_profile_path`

## Multi-host
Define multiple BMC endpoints under `hosts`:
```yaml
hosts:
  - id: bmc1
    endpoint: "https://bmc1.local"
    username: "admin"
    password: "changeme"
  - id: bmc2
    endpoint: "https://bmc2.local"
    username: "admin"
    password: "changeme"
    insecure_skip_verify: true
default_host: "bmc1"
```

Each host supports:
- `id` (required): unique identifier for the BMC
- `endpoint` (required): Redfish endpoint URL
- `username`, `password`: per-host credentials
- `session_id`, `session_token`: pre-existing session
- `basic_auth`: use basic auth instead of session auth
- `insecure_skip_verify`: skip TLS verification for this host
- `request_timeout`: per-host request timeout

All inventory and action tools accept an optional `host_id` parameter to target a specific BMC. When omitted, the default host is used. Use the `redfish-list-hosts` tool to enumerate available hosts.

## Action policy
- `action_policy.actions_enabled`
- `action_policy.action_allowlist`
- `action_policy.action_denylist`
- `action_policy.resource_allowlist`
- `action_policy.resource_denylist`

To enable the `redfish-raw-request` tool, add `raw` to the action allowlist:
```yaml
action_policy:
  actions_enabled: true
  action_allowlist: "reset,boot,indicator,update,raw"
```

## Session lifecycle (live client)
- The live HTTP client automatically creates a Redfish session on first authenticated request.
- Session is reused for all subsequent requests to the same BMC.
- Session is closed on server shutdown via `Close()`.
- If a session expires (401), the client re-authenticates transparently.

## Retry / backoff (live client)
- Read operations (GET) are retried with exponential backoff on transient errors.
- Retryable statuses: 429, 502, 503, 504, 408.
- Maximum 3 retries with 1s/2s/4s backoff intervals.
- Mutation operations (POST/PATCH/PUT/DELETE) are never retried.

## Environment variables
- `REDFISH_ENDPOINT`
- `REDFISH_USERNAME`
- `REDFISH_PASSWORD`
- `REDFISH_SESSION_ID`
- `REDFISH_SESSION_TOKEN`
- `REDFISH_INSECURE`
- `REDFISH_ACTIONS_ENABLED`
- `REDFISH_ACTION_ALLOWLIST`
- `REDFISH_ACTION_DENYLIST`
- `REDFISH_RESOURCE_ALLOWLIST`
- `REDFISH_RESOURCE_DENYLIST`
