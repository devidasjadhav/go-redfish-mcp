package redfish

import (
	"encoding/json"
	"testing"
)

func TestClientStatusJSON(t *testing.T) {
	st := ClientStatus{
		Endpoint:           "https://192.168.1.100",
		AuthMode:           "session",
		Connected:          true,
		TotalOps:           42,
		FailuresByCategory: map[string]int64{"auth": 1, "timeout": 2},
		LastError:          "context deadline exceeded",
	}

	data, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var parsed ClientStatus
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if parsed.TotalOps != 42 {
		t.Fatalf("expected total_ops 42, got %d", parsed.TotalOps)
	}
	if parsed.FailuresByCategory["auth"] != 1 {
		t.Fatalf("expected auth failures 1")
	}
}

func TestStatusTracker(t *testing.T) {
	tracker := newStatusTracker("https://test", "session")

	tracker.setConnected(true)
	tracker.recordSuccess()
	tracker.recordSuccess()
	tracker.recordFailure("timeout", &testErr{"timed out"})

	st := tracker.status()
	if st.TotalOps != 3 {
		t.Fatalf("expected 3 ops, got %d", st.TotalOps)
	}
	if st.FailuresByCategory["timeout"] != 1 {
		t.Fatalf("expected 1 timeout failure")
	}
	if st.LastError != "timed out" {
		t.Fatalf("expected last error 'timed out', got %q", st.LastError)
	}
	if !st.Connected {
		t.Fatalf("expected connected")
	}
}

type testErr struct{ msg string }

func (e *testErr) Error() string { return e.msg }
