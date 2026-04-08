package redfish

import (
	"testing"
)

func TestMockClientServiceRoot(t *testing.T) {
	c := NewMockClient()
	root, err := c.ServiceRoot()
	if err != nil {
		t.Fatal(err)
	}
	if root.Vendor != "MockVendor" {
		t.Errorf("expected MockVendor, got %q", root.Vendor)
	}
	if root.RedfishVersion != "1.23.1" {
		t.Errorf("expected version 1.23.1, got %q", root.RedfishVersion)
	}
}

func TestMockClientSystems(t *testing.T) {
	c := NewMockClient()
	systems, err := c.Systems()
	if err != nil {
		t.Fatal(err)
	}
	if len(systems) != 2 {
		t.Fatalf("expected 2 systems, got %d", len(systems))
	}
}

func TestMockClientGetSystemNotFound(t *testing.T) {
	c := NewMockClient()
	_, err := c.GetSystem("nonexistent")
	if err == nil {
		t.Fatal("expected error for missing system")
	}
}

func TestMockClientManagers(t *testing.T) {
	c := NewMockClient()
	managers, err := c.Managers()
	if err != nil {
		t.Fatal(err)
	}
	if len(managers) != 1 {
		t.Fatalf("expected 1 manager, got %d", len(managers))
	}
}

func TestMockClientChassis(t *testing.T) {
	c := NewMockClient()
	chassis, err := c.Chassis()
	if err != nil {
		t.Fatal(err)
	}
	if len(chassis) != 1 {
		t.Fatalf("expected 1 chassis, got %d", len(chassis))
	}
}

func TestMockClientLogEntriesPagination(t *testing.T) {
	c := NewMockClient()
	result, err := c.LogEntries("system", "System.1", "SEL", 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(result.Entries))
	}
	if result.NextLink == "" {
		t.Fatal("expected next link for remaining entries")
	}
	if result.TotalCount != 3 {
		t.Fatalf("expected total 3, got %d", result.TotalCount)
	}
}

func TestMockClientResetSystemAsync(t *testing.T) {
	c := NewMockClient()
	result, err := c.ResetSystem("System.1", "ForceRestart")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Accepted {
		t.Fatal("expected async accepted")
	}
	if result.TaskURI == "" {
		t.Fatal("expected task URI")
	}
}

func TestMockClientStatus(t *testing.T) {
	c := NewMockClient()
	_, _ = c.Systems()
	_, _ = c.GetSystem("nonexistent")

	st := c.Status()
	if st.TotalOps != 2 {
		t.Fatalf("expected 2 ops, got %d", st.TotalOps)
	}
	if !st.Connected {
		t.Fatal("expected connected")
	}
	if st.FailuresByCategory["not_found"] != 1 {
		t.Fatalf("expected 1 not_found failure, got %d", st.FailuresByCategory["not_found"])
	}
}

func TestMockClientFirmwareInventory(t *testing.T) {
	c := NewMockClient()
	items, err := c.FirmwareInventory()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 firmware items, got %d", len(items))
	}
}

func TestMockClientUpdateService(t *testing.T) {
	c := NewMockClient()
	us, err := c.UpdateService()
	if err != nil {
		t.Fatal(err)
	}
	if !us.MultipartSupported {
		t.Fatal("expected multipart supported")
	}
}
