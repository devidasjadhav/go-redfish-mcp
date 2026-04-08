package redfish

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestAuditEntryJSON(t *testing.T) {
	entry := AuditEntry{
		Timestamp:  time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC),
		Tool:       "redfish-reset-system",
		TargetURI:  "/redfish/v1/Systems/System.1",
		Action:     "reset",
		Parameters: "abc123",
		Status:     "success",
		TaskURI:    "/redfish/v1/TaskService/Tasks/Task-1",
	}

	data, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	text := string(data)
	if !strings.Contains(text, `"tool":"redfish-reset-system"`) {
		t.Fatalf("expected tool in json: %s", text)
	}
	if !strings.Contains(text, `"parameters_hash":"abc123"`) {
		t.Fatalf("expected parameters hash in json: %s", text)
	}
}

func TestHashParamsDeterministic(t *testing.T) {
	a := map[string]interface{}{"system_id": "System.1", "reset_type": "ForceRestart"}
	b := map[string]interface{}{"system_id": "System.1", "reset_type": "ForceRestart"}

	ha := hashParams(a)
	hb := hashParams(b)
	if ha == "" || hb == "" {
		t.Fatal("expected non-empty hash")
	}
	if ha != hb {
		t.Fatalf("expected deterministic hashes, got %s and %s", ha, hb)
	}
}
