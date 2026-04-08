//go:build integration

package main

import (
	"context"
	"testing"

	"github.com/devidasjadhav/go-redfish-mcp/redfish"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStdioIntegration(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server := mcp.NewServer(&mcp.Implementation{Name: "integration-server", Version: "0.0.1"}, nil)
	policy, err := redfish.LoadActionPolicy(&redfish.ActionPolicyOverrides{ActionsEnabled: boolPtrIntegration(true)})
	if err != nil {
		t.Fatal(err)
	}
	redfish.RegisterTools(server, redfish.NewMockClient(), policy)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	go func() {
		_ = server.Run(ctx, serverTransport)
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "integration-client", Version: "0.0.1"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	defer cs.Close()

	list, err := cs.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("list tools failed: %v", err)
	}
	if len(list.Tools) < 19 {
		t.Fatalf("expected at least 19 tools, got %d", len(list.Tools))
	}

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "redfish-get-service-root", Arguments: map[string]interface{}{}})
	if err != nil {
		t.Fatalf("service root call failed: %v", err)
	}
	if res.IsError {
		t.Fatalf("service root should succeed")
	}
}

func boolPtrIntegration(v bool) *bool { return &v }
