//go:build integration

package main

import (
	"context"
	"strings"
	"testing"

	"github.com/devidasjadhav/go-redfish-mcp/redfish"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func boolPtrMulti(v bool) *bool { return &v }

func TestMultiHostListHostsTool(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server := mcp.NewServer(&mcp.Implementation{Name: "multihost-test", Version: "0.0.1"}, nil)
	policy, _ := redfish.LoadActionPolicy(&redfish.ActionPolicyOverrides{ActionsEnabled: boolPtrMulti(false)})

	hosts := []redfish.HostConfig{
		{ID: "bmc1", Endpoint: "https://bmc1.local"},
		{ID: "bmc2", Endpoint: "https://bmc2.local"},
	}
	registry, err := redfish.NewHostRegistry(hosts, nil, "bmc1", true)
	if err != nil {
		t.Fatalf("registry failed: %v", err)
	}
	defer registry.Close()

	defaultClient, _ := registry.Default()
	redfish.RegisterTools(server, defaultClient, policy, registry)

	st, ct := mcp.NewInMemoryTransports()
	go func() { _ = server.Run(ctx, st) }()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.0.1"}, nil)
	cs, err := mcpClient.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	defer cs.Close()

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "redfish-list-hosts", Arguments: map[string]interface{}{}})
	if err != nil {
		t.Fatalf("list-hosts call failed: %v", err)
	}
	if res.IsError {
		t.Fatalf("list-hosts returned error: %s", resultTextMulti(res))
	}
	text := resultTextMulti(res)
	if !strings.Contains(text, "bmc1") || !strings.Contains(text, "bmc2") {
		t.Fatalf("expected both hosts in output, got: %s", text)
	}
}

func resultTextMulti(res *mcp.CallToolResult) string {
	if res == nil {
		return ""
	}
	parts := make([]string, 0, len(res.Content))
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n")
}
