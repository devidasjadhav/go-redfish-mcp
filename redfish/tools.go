package redfish

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterTools registers all Redfish MCP tools on the server.
func RegisterTools(s *mcp.Server, client Client, actionPolicy *ActionPolicy, registry ...*HostRegistry) {
	registerInventoryToolsImpl(s, client)
	registerStatusTools(s, client)
	registerActionTools(s, client, actionPolicy)
	registerUpdateTools(s, client, actionPolicy)
	registerTaskTools(s, client)
}
