package redfish

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// executeTool wraps a client operation with logging, error normalization, and status tracking.
func executeTool(ctx context.Context, client Client, operation func(c Client) (*mcp.CallToolResult, error)) (*mcp.CallToolResult, any, error) {
	start := time.Now()

	result, err := operation(client)
	duration := time.Since(start)

	if err != nil {
		ne := CategorizeError(err)
		log.Printf("redfish op failed category=%s duration=%s err=%v", ne.Category, duration, err)

		errMsg := fmt.Sprintf("Redfish operation failed: %s", ne.Error())
		if len(ne.ExtendedInfo) > 0 {
			if infoJSON, marshalErr := json.Marshal(ne.ExtendedInfo); marshalErr == nil {
				errMsg += fmt.Sprintf("\nExtended Info: %s", string(infoJSON))
			}
		}

		return errorResult(errMsg), nil, nil
	}

	log.Printf("redfish op success duration=%s", duration)
	return result, nil, nil
}

// errorResult returns an MCP error result with the given message.
func errorResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
		IsError: true,
	}
}

// successResult returns an MCP success result with plain text.
func successResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}
}

// successResultWithJSON returns an MCP result with a human-readable summary followed by a JSON payload.
func successResultWithJSON(summary string, payload interface{}) *mcp.CallToolResult {
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return successResult(summary)
	}

	text := fmt.Sprintf("%s\n\n```json\n%s\n```", summary, string(data))
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}
}
