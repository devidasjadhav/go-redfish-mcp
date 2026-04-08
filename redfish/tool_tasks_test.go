package redfish

import (
	"strings"
	"testing"
)

func TestGetTaskReturnsState(t *testing.T) {
	policy, _ := LoadActionPolicy(&ActionPolicyOverrides{ActionsEnabled: boolPtr(false)})
	cs, cleanup := setupTestSessionWithPolicy(t, policy)
	defer cleanup()

	res := callTool(t, cs, "redfish-get-task", map[string]interface{}{"task_uri": "/redfish/v1/TaskService/Tasks/Task-1"})
	if res.IsError {
		t.Fatalf("expected success, got: %s", resultText(res))
	}
	if !strings.Contains(resultText(res), "Task-1") {
		t.Fatalf("expected task id in output, got: %s", resultText(res))
	}
}

func TestTaskMonitorWaitCompletion(t *testing.T) {
	policy, _ := LoadActionPolicy(&ActionPolicyOverrides{ActionsEnabled: boolPtr(false)})
	cs, cleanup := setupTestSessionWithPolicy(t, policy)
	defer cleanup()

	res := callTool(t, cs, "redfish-get-task-monitor", map[string]interface{}{"monitor_uri": "/redfish/v1/TaskMonitor/Update-1", "wait": true, "wait_timeout": "2s", "poll_interval": "100ms"})
	if res.IsError {
		t.Fatalf("expected success, got: %s", resultText(res))
	}
	if !strings.Contains(resultText(res), "completed") {
		t.Fatalf("expected completed status, got: %s", resultText(res))
	}
}
