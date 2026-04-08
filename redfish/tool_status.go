package redfish

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerStatusTools(s *mcp.Server, client Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get-redfish-client-status",
			Description: "Returns Redfish client operational diagnostics including endpoint, auth mode, connection state, operation counts, and failure breakdown by category.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args EmptyArgs) (*mcp.CallToolResult, any, error) {
			status := client.Status()
			data, err := json.MarshalIndent(status, "", "  ")
			if err != nil {
				return errorResult("failed to marshal status: " + err.Error()), nil, nil
			}
			return successResult(string(data)), nil, nil
		},
	)
}
