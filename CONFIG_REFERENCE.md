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

## Action policy
- `action_policy.actions_enabled`
- `action_policy.action_allowlist`
- `action_policy.action_denylist`
- `action_policy.resource_allowlist`
- `action_policy.resource_denylist`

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
