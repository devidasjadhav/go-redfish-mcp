package redfish

import (
	"strings"
	"testing"
)

func TestSimpleUpdateToolReturnsAsyncMetadata(t *testing.T) {
	policy, _ := LoadActionPolicy(&ActionPolicyOverrides{ActionsEnabled: boolPtr(true)})
	cs, cleanup := setupTestSessionWithPolicy(t, policy)
	defer cleanup()

	res := callTool(t, cs, "redfish-simple-update", map[string]interface{}{"image_uri": "https://example.local/fw.bin"})
	if res.IsError {
		t.Fatalf("expected success, got error: %s", resultText(res))
	}
	if !strings.Contains(resultText(res), "task_monitor_uri") {
		t.Fatalf("expected async metadata, got: %s", resultText(res))
	}
}

func TestStartUpdateToolWorks(t *testing.T) {
	policy, _ := LoadActionPolicy(&ActionPolicyOverrides{ActionsEnabled: boolPtr(true)})
	cs, cleanup := setupTestSessionWithPolicy(t, policy)
	defer cleanup()

	res := callTool(t, cs, "redfish-start-update", map[string]interface{}{})
	if res.IsError {
		t.Fatalf("expected success, got: %s", resultText(res))
	}
}

func TestUpdateToolsPolicyRejected(t *testing.T) {
	policy, _ := LoadActionPolicy(&ActionPolicyOverrides{ActionsEnabled: boolPtr(false)})
	cs, cleanup := setupTestSessionWithPolicy(t, policy)
	defer cleanup()

	res := callTool(t, cs, "redfish-simple-update", map[string]interface{}{"image_uri": "https://example.local/fw.bin"})
	if !res.IsError {
		t.Fatal("expected policy rejection")
	}
}
