# go-redfish-mcp

Redfish MCP server in Go with safe-by-default mutation policy, multi-host support, and deterministic mock mode.

## Build
```bash
make build
```

## Run (mock mode)
```bash
./redfish-server --mock-mode --transport stdio
```

## Run (HTTP streamable)
```bash
./redfish-server --mock-mode --transport streamable
```

Health endpoint:
```bash
curl http://127.0.0.1:8080/health
```

## Configure
- Use `server-config.yaml` as a starting template.
- Config precedence: CLI flags > config file > defaults.
- Multi-host: define a `hosts` array in config, each with its own `id`, `endpoint`, and credentials.

## Tool coverage
- Inventory: service root, systems, managers, chassis, update service, firmware/software inventory, logs
- Actions (policy-gated): reset system/manager, set boot, location indicator, update flows
- Tasks: get task, poll task monitor
- Diagnostics: `get-redfish-client-status`
- Multi-host: `redfish-list-hosts` (lists all registered BMC endpoints)
- Advanced: `redfish-raw-request` (policy-gated raw HTTP to BMC; requires `raw` in allowlist)

## Client backends
- **Mock**: deterministic fixtures for CI/testing (default when `--mock-mode`).
- **Live HTTP**: direct Redfish REST with session login/logout lifecycle and exponential-backoff retry on transient failures (429, 502, 503, 504, 408).
- **Gofish**: optional gofish-backed client for core resource reads and resets (`NewGofishClient`).

## Protocol guards
All action tools validate inputs against Redfish protocol semantics:
- `ValidateResetType`: only allows reset types advertised by the BMC's `AllowableValues`.
- `ValidateApplyTime`: only allows apply-time values from the update service.
- `ValidateActionTarget`: ensures action URIs point to valid Redfish paths.
- `ExtractAllowableValues` / `ResolveActionURI`: parse and resolve BMC-advertised capabilities.

## Session lifecycle
The live client performs session-based authentication:
- Creates a Redfish session on first request (`POST /redfish/v1/SessionService/Sessions`).
- Reuses the session token for subsequent requests.
- Closes the session on `Close()` (`DELETE /redfish/v1/SessionService/Sessions/{id}`).

## Tests
```bash
make test
make test-race
make test-integration
```

## Docker
```bash
make docker
```
