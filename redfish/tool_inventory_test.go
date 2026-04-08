package redfish

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func setupTestSession(t *testing.T) (*mcp.ClientSession, func()) {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	server := mcp.NewServer(&mcp.Implementation{Name: "test-server", Version: "0.0.1"}, nil)
	client := NewMockClient()
	RegisterTools(server, client, nil)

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

func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]interface{}) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %q failed: %v", name, err)
	}
	return res
}

func resultText(res *mcp.CallToolResult) string {
	if res == nil {
		return ""
	}
	parts := make([]string, 0, len(res.Content))
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		} else {
			parts = append(parts, fmt.Sprintf("%T", c))
		}
	}
	return strings.Join(parts, "\n")
}

func TestServiceRootTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-get-service-root", nil)
	text := resultText(result)
	if !strings.Contains(text, "MockVendor") {
		t.Errorf("expected MockVendor in output, got: %s", text)
	}
}

func TestListSystemsTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-list-systems", nil)
	text := resultText(result)
	if !strings.Contains(text, "System.1") {
		t.Errorf("expected System.1 in output")
	}
	if !strings.Contains(text, "2 system(s)") {
		t.Errorf("expected 2 systems in summary")
	}
}

func TestGetSystemTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-get-system", map[string]interface{}{"system_id": "System.1"})
	text := resultText(result)
	if !strings.Contains(text, "PowerEdge Mock") {
		t.Errorf("expected model in output, got: %s", text)
	}
}

func TestGetSystemToolMissingID(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-get-system", map[string]interface{}{"system_id": ""})
	if !result.IsError {
		t.Error("expected error for empty system_id")
	}
}

func TestGetSystemToolNotFound(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-get-system", map[string]interface{}{"system_id": "nonexistent"})
	if !result.IsError {
		t.Error("expected error for nonexistent system")
	}
}

func TestListManagersTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-list-managers", nil)
	text := resultText(result)
	if !strings.Contains(text, "BMC.1") {
		t.Errorf("expected BMC.1 in output")
	}
}

func TestGetManagerTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-get-manager", map[string]interface{}{"manager_id": "BMC.1"})
	text := resultText(result)
	if !strings.Contains(text, "iDRAC Mock") {
		t.Errorf("expected model in output")
	}
}

func TestListChassisTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-list-chassis", nil)
	text := resultText(result)
	if !strings.Contains(text, "Chassis.1") {
		t.Errorf("expected Chassis.1 in output")
	}
}

func TestGetUpdateServiceTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-get-update-service", nil)
	text := resultText(result)
	if !strings.Contains(text, "multipart=true") {
		t.Errorf("expected multipart in output")
	}
}

func TestListFirmwareInventoryTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-list-firmware-inventory", nil)
	text := resultText(result)
	if !strings.Contains(text, "BIOS") {
		t.Errorf("expected BIOS in output")
	}
}

func TestListSoftwareInventoryTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-list-software-inventory", nil)
	text := resultText(result)
	if !strings.Contains(text, "OS Collector") {
		t.Errorf("expected OS Collector in output")
	}
}

func TestListLogServicesTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-list-log-services", map[string]interface{}{
		"parent_type": "system", "parent_id": "System.1",
	})
	text := resultText(result)
	if !strings.Contains(text, "SEL") {
		t.Errorf("expected SEL in output")
	}
}

func TestListLogServicesToolMissingArgs(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-list-log-services", map[string]interface{}{
		"parent_type": "", "parent_id": "",
	})
	if !result.IsError {
		t.Error("expected error for missing args")
	}
}

func TestReadLogEntriesTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	result := callTool(t, cs, "redfish-read-log-entries", map[string]interface{}{
		"parent_type": "system", "parent_id": "System.1", "log_service_id": "SEL", "top": 2,
	})
	text := resultText(result)
	if !strings.Contains(text, "2 returned") {
		t.Errorf("expected 2 returned in output, got: %s", text)
	}
}

func TestGetClientStatusTool(t *testing.T) {
	cs, cleanup := setupTestSession(t)
	defer cleanup()
	callTool(t, cs, "redfish-list-systems", nil)
	result := callTool(t, cs, "get-redfish-client-status", nil)
	text := resultText(result)
	if !strings.Contains(text, "mock-bmc.local") {
		t.Errorf("expected endpoint in status output")
	}
}
