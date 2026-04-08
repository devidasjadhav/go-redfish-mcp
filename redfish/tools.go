package redfish

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisterTools registers all Redfish MCP tools on the server.
func RegisterTools(s *mcp.Server, client Client, actionPolicy *ActionPolicy, registry ...*HostRegistry) {
	registerInventoryToolsImpl(s, client)
	registerStatusTools(s, client)
	registerActionTools(s, client, actionPolicy)
	registerUpdateTools(s, client, actionPolicy)
	registerTaskTools(s, client)
	registerAdvancedTools(s, client, actionPolicy)
	if len(registry) > 0 && registry[0] != nil {
		registerHostTools(s, registry[0])
	}
}

func registerHostTools(s *mcp.Server, reg *HostRegistry) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-list-hosts",
			Description: "Lists all configured Redfish host endpoints with their IDs and connection status.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args EmptyArgs) (*mcp.CallToolResult, any, error) {
			entries := reg.List()
			type hostInfo struct {
				ID        string       `json:"id"`
				Connected bool         `json:"connected"`
				Status    ClientStatus `json:"status"`
			}
			hosts := make([]hostInfo, 0, len(entries))
			var lines []string
			for _, e := range entries {
				st := e.Client.Status()
				hosts = append(hosts, hostInfo{ID: e.ID, Connected: st.Connected, Status: st})
				lines = append(lines, fmt.Sprintf("- %s: connected=%v endpoint=%s", e.ID, st.Connected, st.Endpoint))
			}
			summary := fmt.Sprintf("Found %d host(s):\n%s", len(hosts), strings.Join(lines, "\n"))
			return successResultWithJSON(summary, hosts), nil, nil
		},
	)
}
