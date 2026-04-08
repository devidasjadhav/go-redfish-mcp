# go-redfish-mcp

Redfish MCP server in Go with safe-by-default mutation policy and deterministic mock mode.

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

## Tool coverage
- Inventory: service root, systems, managers, chassis, update service, firmware/software inventory, logs
- Actions (policy-gated): reset system/manager, set boot, location indicator, update flows
- Tasks: get task, poll task monitor
- Diagnostics: `get-redfish-client-status`

## Tests
```bash
make test
make test-race
make test-integration
```
