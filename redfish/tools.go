package redfish

import "github.com/modelcontextprotocol/go-sdk/mcp"

// ActionPolicy controls which mutation operations are permitted.
// Full implementation in action_policy.go (step 11).
type ActionPolicy struct{}

// RegisterTools registers all Redfish MCP tools on the server.
func RegisterTools(s *mcp.Server, client Client, actionPolicy *ActionPolicy) {
	registerInventoryTools(s, client)
	registerStatusTools(s, client)
}

// registerInventoryTools is a placeholder until step 09.
func registerInventoryTools(s *mcp.Server, client Client) {}
