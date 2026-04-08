package redfish

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func setupTestSessionWithPolicy(t *testing.T, policy *ActionPolicy) (*mcp.ClientSession, func()) {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	server := mcp.NewServer(&mcp.Implementation{Name: "test-server", Version: "0.0.1"}, nil)
	client := NewMockClient()
	RegisterTools(server, client, policy)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	go func() {
		_ = server.Run(ctx, serverTransport)
	}()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.0.1"}, nil)
	cs, err := mcpClient.Connect(ctx, clientTransport, nil)
	if err != nil {
		cancel()
		t.Fatalf("client connect failed: %v", err)
	}

	cleanup := func() {
		_ = cs.Close()
		cancel()
	}
	return cs, cleanup
}

func TestActionToolsRejectedWhenPolicyDisabled(t *testing.T) {
	policy, err := LoadActionPolicy(&ActionPolicyOverrides{ActionsEnabled: boolPtr(false)})
	if err != nil {
		t.Fatal(err)
	}
	cs, cleanup := setupTestSessionWithPolicy(t, policy)
	defer cleanup()

	res := callTool(t, cs, "redfish-reset-system", map[string]interface{}{"system_id": "System.1", "reset_type": "ForceRestart"})
	if !res.IsError {
		t.Fatal("expected reset system to be rejected")
	}
}

func TestActionToolsSucceedWhenPolicyEnabled(t *testing.T) {
	policy, err := LoadActionPolicy(&ActionPolicyOverrides{ActionsEnabled: boolPtr(true)})
	if err != nil {
		t.Fatal(err)
	}
	cs, cleanup := setupTestSessionWithPolicy(t, policy)
	defer cleanup()

	res := callTool(t, cs, "redfish-set-system-boot", map[string]interface{}{"system_id": "System.1", "boot_source": "Pxe"})
	if res.IsError {
		t.Fatalf("expected success, got error: %s", resultText(res))
	}
}

func TestActionToolsDenylistBlocksResource(t *testing.T) {
	policy, err := LoadActionPolicy(&ActionPolicyOverrides{ActionsEnabled: boolPtr(true), ResourceDenylist: strPtr("/redfish/v1/Systems/System.1")})
	if err != nil {
		t.Fatal(err)
	}
	cs, cleanup := setupTestSessionWithPolicy(t, policy)
	defer cleanup()

	res := callTool(t, cs, "redfish-reset-system", map[string]interface{}{"system_id": "System.1", "reset_type": "ForceRestart"})
	if !res.IsError {
		t.Fatal("expected denylisted resource to be rejected")
	}
	if !strings.Contains(resultText(res), "denied") {
		t.Fatalf("expected denied message, got: %s", resultText(res))
	}
}

func TestActionToolAsyncMetadata(t *testing.T) {
	policy, err := LoadActionPolicy(&ActionPolicyOverrides{ActionsEnabled: boolPtr(true)})
	if err != nil {
		t.Fatal(err)
	}
	cs, cleanup := setupTestSessionWithPolicy(t, policy)
	defer cleanup()

	res := callTool(t, cs, "redfish-reset-system", map[string]interface{}{"system_id": "System.1", "reset_type": "ForceRestart"})
	if res.IsError {
		t.Fatalf("expected success, got error: %s", resultText(res))
	}
	text := resultText(res)
	if !strings.Contains(text, "task_uri") {
		t.Fatalf("expected async task metadata, got: %s", text)
	}
}

func boolPtr(v bool) *bool    { return &v }
func strPtr(v string) *string { return &v }
