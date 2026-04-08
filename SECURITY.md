# Security Notes

## Safe defaults
- Mutating tools are disabled by default.
- Enable actions only with explicit policy (`actions_enabled=true` or `REDFISH_ACTIONS_ENABLED=true`).

## Policy controls
- Action allow/deny lists: `REDFISH_ACTION_ALLOWLIST`, `REDFISH_ACTION_DENYLIST`
- Resource allow/deny lists: `REDFISH_RESOURCE_ALLOWLIST`, `REDFISH_RESOURCE_DENYLIST`
- Denylists always take precedence over allowlists.

## Secrets
- Use environment variables or config files with restricted permissions.
- Do not store credentials in logs or shell history.

## Transport/TLS
- Keep `insecure_skip_verify: false` in production.
- Enabling insecure mode should be limited to lab/dev environments.
