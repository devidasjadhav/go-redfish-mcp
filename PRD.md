# PRD: Redfish MCP Server (Go + gofish)

## 1) Overview

### Product Name
Redfish MCP Server

### Vision
Provide a secure, operator-friendly MCP server that gives AI agents controlled access to Redfish-managed infrastructure (BMCs, chassis, systems, storage, firmware, logs, telemetry) using standardized tools built on `github.com/stmcginnis/gofish`.

### Why This Product
Modern infrastructure exposes rich Redfish APIs, but direct usage is verbose, vendor-variable, and risky for write operations. This product should make common operations simple and safe while still allowing advanced workflows.

### Inspiration and Learned Principles (from this repo)
This PRD intentionally carries forward successful patterns from the Modbus MCP server in this repository:

- Safe defaults for mutating operations (writes/actions disabled by default).
- Explicit, validated policy gates before any state-changing call.
- Strong config precedence (`flags > config file > defaults`).
- Deterministic mock mode for CI and local development.
- Tool registration split by domain plus shared helper layers.
- Typed tool contracts (JSON schema from Go structs).
- Operational diagnostics as first-class tools.

## 2) Goals and Non-Goals

### Goals
- Expose high-value Redfish operations through structured MCP tools.
- Support both read-only and controlled mutation workflows.
- Provide consistent behavior across vendors via gofish + normalization.
- Include asynchronous task handling for long-running Redfish actions.
- Enable robust testing without physical hardware.
- Offer transport flexibility (`stdio`, `sse`, `streamable`).

### Non-Goals (v1)
- Full coverage of every Redfish schema/action.
- Vendor-specific OEM action parity beyond generic passthrough.
- Multi-tenant auth/billing features.
- UI/dashboard (server-only MCP runtime).

## 3) Target Users and Use Cases

### Primary Users
- SRE / Infra Ops engineers
- Data center automation engineers
- Platform reliability teams
- AI agents operating runbooks

### Core Use Cases
- Inventory: list systems/managers/chassis and health.
- Operations: reset host, toggle identify LED, power operations.
- Firmware: inspect update inventory, trigger simple update/start update.
- Diagnostics: fetch logs, status summaries, protocol/service capabilities.
- Safety: run read-only in production by default; enable guarded actions in controlled windows.

## 4) Functional Requirements

### 4.1 Connection and Session Management
- Connect to Redfish endpoint with gofish `Connect`/`ConnectContext`.
- Support auth modes:
  - Session token auth (preferred default).
  - Basic auth (optional, explicit opt-in).
  - Preexisting session injection.
- Logout behavior:
  - Best-effort `Logout()` on graceful shutdown.
  - Ensure canceled request contexts do not leak active sessions.

### 4.2 Discovery and Read Tools (v1 Required)
- `redfish-get-service-root`
  - Returns vendor/product/version/protocol features supported.
- `redfish-list-systems`
  - Returns ComputerSystem collection summary (id, name, power state, health).
- `redfish-get-system`
  - Returns detailed system object by id or URI.
- `redfish-list-managers`
  - Returns Manager collection summary.
- `redfish-get-manager`
  - Returns detailed manager object.
- `redfish-list-chassis`
  - Returns chassis summary + health.
- `redfish-get-update-service`
  - Returns UpdateService details (push URIs, capabilities, image format support).
- `redfish-list-firmware-inventory`
  - Returns firmware inventory items.
- `redfish-list-software-inventory`
  - Returns software inventory items.
- `redfish-list-log-services`
  - Resolve manager/system/chassis log services.
- `redfish-read-log-entries`
  - Read entries with pagination controls (`top`, `skip`, optional limit).
  - Return and honor `Members@odata.count` and `Members@odata.nextLink` when present.
- `redfish-get-task`
  - Retrieve task details by URI/id.
- `redfish-get-task-monitor`
  - Poll monitor URI for async action status.

### 4.3 Action/Mutation Tools (v1 Required, policy-gated)
- `redfish-reset-system`
  - Uses `ComputerSystem.Reset(resetType)`.
  - Validate `resetType` against supported/allowable values where available.
- `redfish-reset-manager`
  - Uses `Manager.Reset(resetType)`.
- `redfish-set-system-boot`
  - Safe wrapper for boot override fields.
  - Support apply-time semantics where service supports settings object.
- `redfish-set-location-indicator`
  - Toggle `LocationIndicatorActive` for system/chassis/manager where supported.
- `redfish-simple-update`
  - Uses `UpdateService.SimpleUpdate(params)`.
  - Accepts image URI + optional targets + transfer protocol + force/stage.
- `redfish-multipart-http-push-update`
  - Preferred push workflow when `MultipartHttpPushUri` is exposed.
  - Supports Redfish update parameters payload and file upload semantics.
- `redfish-start-update`
  - Uses `UpdateService.StartUpdate()` when staged updates require explicit start.

### 4.3.1 Concurrency and State Safety (MUST)
- For `PATCH`/`PUT` writes, include conditional update support using `If-Match` with ETag when service exposes ETags.
- Expose optional tool args for optimistic concurrency:
  - `if_match`
  - `if_none_match` (read and cache efficiency use cases)
- If a resource exposes `@Redfish.Settings`, support updating settings URI as fallback pattern where direct resource patch is read-only.

### 4.3.2 Apply-Time Semantics (MUST)
- Support `@Redfish.OperationApplyTime` in action/create/delete requests where service advertises support via `@Redfish.OperationApplyTimeSupport`.
- Support `@Redfish.SettingsApplyTime` / preferred apply-time semantics for settings-based updates where supported.
- Validate requested apply-time value against service-advertised supported values before submission.

### 4.4 Optional Advanced Tools (v1.1+)
- `redfish-activate-update-targets` (`UpdateService.Activate`).
- `redfish-raw-request` (strictly guarded; for advanced/OEM workflows).
- `redfish-oem-action` (URI + action body passthrough with policy constraints).

### 4.5 Async Task Handling
- Any tool that may return a Redfish async task must return structured output:
  - `accepted` (bool)
  - `task_uri` / `task_monitor_uri`
  - `initial_http_status`
  - `message`
- Add helper polling logic with timeout/backoff for optional synchronous wait mode.

### 4.6 Error Normalization
- Normalize gofish/HTTP errors to categories:
  - `auth`, `permission`, `not_found`, `validation`, `conflict`, `rate_limit`, `transport`, `timeout`, `remote`, `unknown`
- Preserve Redfish message registry payload (`@Message.ExtendedInfo`) when available.
- Return operator-usable errors in MCP text content + structured metadata.
- Include Redfish message identifiers and `@Message.ExtendedInfo` array details in normalized output when present.

### 4.7 Protocol-Semantic Compliance (MUST)
- Query parameter handling:
  - Detect support from `ProtocolFeaturesSupported`.
  - Use only supported query options per-resource.
  - Treat unsupported `$` query parameters as server capability gaps (expect HTTP `501` behavior).
- Action invocation:
  - Resolve action URIs from the resource `Actions` object `target` field (no hardcoded action endpoints).
  - Use `@Redfish.ActionInfo` when available to validate required/allowed parameters.
  - If no required parameters, send `{}` as action body for compatibility.
- Async operation handling:
  - Treat HTTP `202` with `Location` task monitor URI as asynchronous success-in-progress.
  - Preserve status transitions and final resource/task retrieval logic.
- Request headers:
  - Send `OData-Version: 4.0` on Redfish requests.

## 5) Safety, Policy, and Security Requirements

### 5.1 Safe Defaults
- Mutations disabled by default (`REDFISH_ACTIONS_ENABLED=false`).
- Read operations always enabled unless endpoint access fails.

### 5.2 Action Policy Model
- Policy dimensions:
  - Allowed resources (systems/managers/chassis URI prefixes or IDs).
  - Allowed actions (reset, boot config, update, indicator, raw request).
  - Optional maintenance window constraints.
  - Optional denylist (always higher priority than allowlist).
- Policy checked before every mutating tool call.

### 5.3 Secret Handling
- Credentials accepted via env/config, never logged.
- Redact headers/tokens/password fields in logs and tool outputs.
- Optional integration point for secret manager (future).

### 5.4 Transport and TLS Security
- Default HTTPS endpoint expected.
- `insecure_skip_verify` default false.
- Expose TLS handshake timeout config.
- Warn loudly when insecure mode is enabled.

### 5.5 Auditability
- Structured audit log for mutating operations:
  - timestamp, tool, target URI/id, parameters hash, result status, task URI (if any).

## 6) Configuration Requirements

### 6.1 Precedence
Follow exact pattern from this repo:
1. CLI flags
2. Config file (YAML/JSON)
3. Built-in defaults

### 6.2 Required Config Fields
- `redfish_endpoint`
- auth (`username/password` or `session_id/session_token`)

### 6.3 Optional Config Fields
- `transport`: `stdio|sse|streamable` (default `streamable`)
- `request_timeout`
- `tls_handshake_timeout`
- `insecure_skip_verify`
- `reuse_connections`
- `max_concurrent_requests`
- `auto_expand`
- `basic_auth`
- `mock_mode`
- `mock_profile_path`
- `action_policy` block

### 6.4 Suggested Env Vars
- `REDFISH_ENDPOINT`
- `REDFISH_USERNAME`
- `REDFISH_PASSWORD`
- `REDFISH_SESSION_ID`
- `REDFISH_SESSION_TOKEN`
- `REDFISH_INSECURE`
- `REDFISH_ACTIONS_ENABLED`
- `REDFISH_ACTION_ALLOWLIST`

## 7) Architecture and Module Layout

Design should mirror this repository’s proven boundaries.

- `main.go`
  - Parse flags, load config, apply overrides, initialize runtime.
- `internal/config`
  - Config schema, load/merge/validate logic.
- `internal/mcpserver`
  - Transport runtime (`stdio`, `sse`, `streamable`).
- `internal/logx`
  - stderr-safe logging and redaction helpers.
- `redfish/client.go`
  - gofish client factory, lifecycle, status counters.
- `redfish/action_policy.go`
  - action safety guardrails.
- `redfish/resource_map.go` (optional)
  - friendly aliases -> canonical URIs/IDs (inspired by tag map concept).
- `redfish/tools.go`
  - centralized tool registration entrypoint.
- `redfish/tool_inventory.go`
  - discovery/read-only tools.
- `redfish/tool_actions.go`
  - mutating tools.
- `redfish/tool_status.go`
  - health/status/diagnostics tools.
- `redfish/tool_helpers.go`
  - common execution wrapper, error mapping.
- `redfish/tool_types.go`
  - request/response schemas.
- `redfish/mock_client.go`
  - deterministic test double over Redfish mockups.

## 8) Mock Mode and Test Strategy

### 8.1 Mock Mode
- Required for CI and local development.
- Load from DMTF mockups bundle (DSP2043) or local fixture directory.
- Simulate:
  - collection traversals
  - action responses (sync + async task flows)
  - common HTTP failures

### 8.2 Tests
- Unit tests
  - config parsing/precedence
  - policy validation
  - error categorization
  - tool argument validation
- Integration tests (stdio + streamable)
  - initialize MCP
  - list tools
  - read workflows
  - guarded write rejection when disabled
  - allowed mutation success path
  - async task polling workflow
- E2E curl scripts (streamable)
  - same style as this repo’s validation workflow

## 9) MCP Tool Contract Requirements

### 9.1 Naming
- Kebab-case tool names:
  - `redfish-list-systems`
  - `redfish-reset-system`

### 9.2 Input Discipline
- Strongly typed args via Go structs + JSON schema.
- Prefer semantic args (`system_id`) with optional raw URI fallback.

### 9.3 Output Shape
- Human-readable summary text (for LLM usability).
- Optional structured payload object encoded in text JSON for advanced parsing.

### 9.4 Long-Running Operations
- Return task metadata and optional `wait` mode parameters:
  - `wait` bool
  - `wait_timeout`
  - `poll_interval`

## 10) Performance and Reliability Requirements

- Configurable HTTP concurrency (`max_concurrent_requests`).
- Configurable connection reuse for high-call workflows.
- Request timeout defaults tuned for BMC latency.
- Circuit-breaker style suppression for repeated transport/auth failures (v1.1).
- Health endpoint in HTTP transports.
- Pagination-safe collection traversal that can follow `Members@odata.nextLink` without unbounded memory growth.

## 11) Observability Requirements

- `get-redfish-client-status` tool must expose:
  - endpoint
  - auth mode
  - total operations
  - failure counts by category
  - last error summary/time
  - active session state
- Structured logs with correlation id per tool call.
- Optional HTTP dump mode for debug (redacted by default).

## 12) Compliance and Standards Alignment

- Primary protocol target: DMTF Redfish aligned to:
  - DSP0266 Redfish Specification `1.23.1`
  - DSP0268 Redfish Data Model Specification `2025.4`
- Library: `github.com/stmcginnis/gofish` (actively maintained, broad schema coverage).
- Respect service-advertised capabilities from ServiceRoot and ActionInfo.
- Avoid assumptions when `AllowableValues` or ActionInfo is absent.

### 12.1 Normative Implementation Rules (derived from DSP0266 / DSP0268)
- Treat Redfish URI/resource semantics as canonical; do not hardcode vendor-only paths for core workflows.
- Respect HTTP method and status-code behavior for actions and updates, including async acceptance flows.
- Parse and surface Redfish standard error payloads and `@Message.ExtendedInfo` whenever available.
- Honor service-advertised protocol features and action constraints before issuing mutating requests.
- Follow Redfish query capability signals (`$expand`, `$filter`, pagination-related support) instead of assuming support.
- Use Data Model-defined property/action names and enum values; reject invalid caller values early with clear errors.
- Preserve compatibility with implementations that only expose `AllowableValues` and not ActionInfo, and vice versa.
- Prefer non-deprecated schema paths/properties in new tools; only use deprecated forms for backward-compatibility fallback.

### 12.2 Specific Realignment Notes from DSP0266 v1.23.1 and DSP0268 2025.4
- New update workflows should prefer `MultipartHttpPushUri` over legacy `HttpPushUri` where available.
- Tooling should leverage payload annotations beyond `AllowableValues`, especially:
  - `@Redfish.WriteableProperties`
  - `@Redfish.CollectionCapabilities`
  - `@Redfish.OperationApplyTimeSupport`
- Collection/list tools should expose both member count and continuation link metadata as first-class outputs.

## 13) Release Plan

### Milestone 1: Core Read-Only
- Config/runtime
- service root/systems/managers/chassis/list tools
- status/diagnostics
- stdio + streamable tests

### Milestone 2: Guarded Actions
- action policy engine
- reset + indicator + boot config tools
- mutation audit logging

### Milestone 3: Update Workflows + Async Tasks
- update service tooling
- simple update/start update
- task monitor/poll tools

### Milestone 4: Mock/E2E Hardening
- richer mock mode
- exhaustive error-path tests
- performance and reliability tuning

## 14) Acceptance Criteria

- Server starts with `mock_mode` and exposes documented tools.
- Read-only operations work with no mutation env vars set.
- Mutating tools return guarded rejection when actions disabled.
- Allowed mutation operations execute successfully when policy permits.
- Async actions provide task metadata and pollable completion path.
- Integration tests pass on `stdio` and `streamable`.
- Docs include curl and MCP examples for both read and action workflows.

## 15) Risks and Mitigations

- Vendor variation in action behavior
  - Mitigation: capability probing + conservative fallbacks.
- Session leaks/timeouts
  - Mitigation: explicit logout, context-aware cleanup, status telemetry.
- Dangerous operations from AI prompts
  - Mitigation: disabled-by-default actions + allowlist + audit trail.
- Large payload and pagination complexity
  - Mitigation: bounded defaults (`top`, `limit`) and explicit pagination args.

## 16) Example Tool Set (Initial)

- `redfish-get-service-root`
- `redfish-list-systems`
- `redfish-get-system`
- `redfish-list-managers`
- `redfish-get-manager`
- `redfish-list-chassis`
- `redfish-list-firmware-inventory`
- `redfish-list-log-services`
- `redfish-read-log-entries`
- `redfish-get-update-service`
- `redfish-reset-system` (guarded)
- `redfish-reset-manager` (guarded)
- `redfish-set-system-boot` (guarded)
- `redfish-set-location-indicator` (guarded)
- `redfish-simple-update` (guarded)
- `redfish-start-update` (guarded)
- `redfish-get-task`
- `redfish-get-task-monitor`
- `get-redfish-client-status`

## 17) Out-of-Scope Backlog (Post-v1)

- EventService subscriptions and event streaming tools.
- Certificate lifecycle full workflows.
- AccountService user/role management tools.
- Bulk orchestration across many endpoints.
- Redfish Interop Profile validation assistant tools.

## 18) Success Metrics

- Time-to-first-inventory under 60 seconds from fresh setup.
- >95% pass rate in CI integration suite.
- Zero unsafe mutations in default configuration.
- Mean time to diagnose common BMC failures reduced via status/error tooling.

## 19) References

- gofish repository: `https://github.com/stmcginnis/gofish`
- gofish package docs: `https://pkg.go.dev/github.com/stmcginnis/gofish`
- DMTF Redfish standards portal: `https://www.dmtf.org/standards/redfish`
- DSP0266 Redfish Specification v1.23.1: `https://www.dmtf.org/sites/default/files/standards/documents/DSP0266_1.23.1.html`
- DSP0268 Redfish Data Model Specification 2025.4: `https://www.dmtf.org/sites/default/files/standards/documents/DSP0268_2025.4.html`
- Redfish specification family (DSP2046, DSP8010/8011)
