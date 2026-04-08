# Security Notes

## Safe defaults
- Mutating tools are disabled by default.
- Enable actions only with explicit policy (`actions_enabled=true` or `REDFISH_ACTIONS_ENABLED=true`).
- The `redfish-raw-request` tool requires `raw` in the action allowlist even when actions are enabled.

## Policy controls
- Action allow/deny lists: `REDFISH_ACTION_ALLOWLIST`, `REDFISH_ACTION_DENYLIST`
- Resource allow/deny lists: `REDFISH_RESOURCE_ALLOWLIST`, `REDFISH_RESOURCE_DENYLIST`
- Denylists always take precedence over allowlists.

## Protocol-semantic guards
- Reset types are validated against the BMC's `AllowableValues` — only values the BMC advertises are accepted.
- Apply-time values for firmware updates are validated against the update service's supported values.
- Action target URIs are validated to ensure they point to legitimate Redfish resource paths.
- These guards prevent an AI agent from sending invalid or unsupported operations to the BMC.

## Session management
- The live client uses Redfish session authentication (`POST /redfish/v1/SessionService/Sessions`).
- Sessions are created on first use and closed on server shutdown.
- Session tokens are stored in memory only and never logged.

## Audit logging
- All tool invocations (both reads and mutations) are logged with timestamp, tool name, parameters (hashed for sensitive values), and result status.
- Audit log entries include a unique request ID for tracing.

## Secrets
- Use environment variables or config files with restricted permissions.
- Do not store credentials in logs or shell history.
- Passwords and session tokens are hashed in audit log output.

## Transport/TLS
- Keep `insecure_skip_verify: false` in production.
- Enabling insecure mode should be limited to lab/dev environments.
- Per-host TLS settings allow granular control in multi-BMC setups.

## Multi-host isolation
- Each BMC endpoint has its own credentials and session.
- Credentials are never shared between hosts.
- The `host_id` parameter is validated against the host registry — unknown hosts are rejected.

## Raw request tool
- `redfish-raw-request` is the most permissive tool — it allows arbitrary HTTP methods and paths.
- It is disabled by default and requires explicit `raw` in the action allowlist.
- Only whitelisted HTTP methods are allowed: GET, POST, PATCH, PUT, DELETE.
- All raw requests are audit-logged with full method and path details.
