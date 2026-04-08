package main

import (
	"context"
	"testing"

	"github.com/devidasjadhav/go-redfish-mcp/redfish"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStage1E2EReadAndGuardedWrite(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server := mcp.NewServer(&mcp.Implementation{Name: "stage1-e2e", Version: "0.0.1"}, nil)
	policy, _ := redfish.LoadActionPolicy(&redfish.ActionPolicyOverrides{ActionsEnabled: boolPtr(false)})
	redfish.RegisterTools(server, redfish.NewMockClient(), policy)

	st, ct := mcp.NewInMemoryTransports()
	go func() { _ = server.Run(ctx, st) }()

	client := mcp.NewClient(&mcp.Implementation{Name: "stage1-e2e-client", Version: "0.0.1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	defer cs.Close()

	if _, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "redfish-list-systems", Arguments: map[string]interface{}{}}); err != nil {
		t.Fatalf("read tool failed: %v", err)
	}

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "redfish-reset-system", Arguments: map[string]interface{}{"system_id": "System.1", "reset_type": "ForceRestart"}})
	if err != nil {
		t.Fatalf("reset tool call failed: %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected reset to be rejected when policy disabled")
	}
}

func boolPtr(v bool) *bool { return &v }
