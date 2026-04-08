package redfish

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerAdvancedTools(s *mcp.Server, client Client, actionPolicy *ActionPolicy) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-raw-request",
			Description: "Issues a raw HTTP request to a Redfish endpoint. Strictly guarded: requires explicit 'raw' action in policy allowlist. Use only for advanced OEM or unsupported workflows.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args RawRequestArgs) (*mcp.CallToolResult, any, error) {
			if err := validateRawPolicy(actionPolicy, args.Method, args.URI); err != nil {
				AuditLog(AuditEntry{Tool: "redfish-raw-request", TargetURI: args.URI, Action: "raw", Status: "rejected", Error: err.Error()})
				return errorResult(err.Error()), nil, nil
			}

			lc, ok := client.(*liveClient)
			if !ok {
				return errorResult("raw request only available with live HTTP client"), nil, nil
			}

			method := strings.ToUpper(strings.TrimSpace(args.Method))
			if method == "" {
				method = "GET"
			}
			allowed := map[string]bool{"GET": true, "POST": true, "PATCH": true, "PUT": true, "DELETE": true}
			if !allowed[method] {
				return errorResult(fmt.Sprintf("method %q not allowed; use GET, POST, PATCH, PUT, or DELETE", method)), nil, nil
			}

			var bodyBytes []byte
			if args.Body != nil {
				var err error
				bodyBytes, err = json.Marshal(args.Body)
				if err != nil {
					return errorResult(fmt.Sprintf("failed to marshal body: %v", err)), nil, nil
				}
			}

			headers, status, respBody, err := lc.do(method, args.URI, bodyBytes, nil)
			if err != nil {
				AuditLog(AuditEntry{Tool: "redfish-raw-request", TargetURI: args.URI, Action: "raw", Status: "error", Error: err.Error()})
				return nil, nil, fmt.Errorf("raw request failed: %w", err)
			}

			AuditLog(AuditEntry{Tool: "redfish-raw-request", TargetURI: args.URI, Action: "raw", Status: "success", Parameters: fmt.Sprintf("method=%s status=%d", method, status)})

			result := map[string]interface{}{
				"status_code": status,
				"headers":     headerMap(headers),
				"body":        json.RawMessage(respBody),
			}
			summary := fmt.Sprintf("Raw %s %s -> HTTP %d", method, args.URI, status)
			return successResultWithJSON(summary, result), nil, nil
		},
	)
}

func validateRawPolicy(policy *ActionPolicy, method, uri string) error {
	if policy == nil || !policy.Enabled() {
		return fmt.Errorf("raw request rejected: actions not enabled")
	}
	if err := policy.ValidateAction("raw", uri); err != nil {
		return fmt.Errorf("raw request rejected: %v", err)
	}
	return nil
}

// RawRequestArgs specifies parameters for a raw Redfish HTTP request.
type RawRequestArgs struct {
	HostID string                 `json:"host_id,omitempty" jsonschema:"description:Optional host identifier"`
	Method string                 `json:"method,omitempty" jsonschema:"description:HTTP method (GET POST PATCH PUT DELETE)"`
	URI    string                 `json:"uri" jsonschema:"description:Redfish resource URI (e.g. /redfish/v1/Systems/1)"`
	Body   map[string]interface{} `json:"body,omitempty" jsonschema:"description:Optional JSON body for PATCH/POST/PUT requests"`
}
