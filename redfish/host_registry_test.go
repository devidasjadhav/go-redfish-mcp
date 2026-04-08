package redfish

import (
	"testing"
)

func TestHostRegistrySingleHost(t *testing.T) {
	reg, err := NewHostRegistry(nil, nil, "", true)
	if err != nil {
		t.Fatalf("NewHostRegistry failed: %v", err)
	}
	defer reg.Close()

	c, err := reg.Get("")
	if err != nil {
		t.Fatalf("Get default failed: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil client")
	}

	ids := reg.IDs()
	if len(ids) != 1 || ids[0] != "default" {
		t.Fatalf("expected [default], got %v", ids)
	}
}

func TestHostRegistryMultiHost(t *testing.T) {
	hosts := []HostConfig{
		{ID: "bmc1", Endpoint: "https://bmc1.local"},
		{ID: "bmc2", Endpoint: "https://bmc2.local"},
	}
	reg, err := NewHostRegistry(hosts, nil, "bmc1", true)
	if err != nil {
		t.Fatalf("NewHostRegistry failed: %v", err)
	}
	defer reg.Close()

	c1, err := reg.Get("bmc1")
	if err != nil {
		t.Fatalf("Get bmc1 failed: %v", err)
	}
	if c1 == nil {
		t.Fatal("expected non-nil client for bmc1")
	}

	_, err = reg.Get("bmc2")
	if err != nil {
		t.Fatalf("Get bmc2 failed: %v", err)
	}

	def, err := reg.Default()
	if err != nil {
		t.Fatalf("Default failed: %v", err)
	}
	if def != c1 {
		t.Fatal("expected default to be bmc1")
	}

	_, err = reg.Get("nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown host")
	}
}

func TestHostIDFromEndpoint(t *testing.T) {
	cases := []struct {
		input, want string
	}{
		{"https://192.168.1.100", "192.168.1.100"},
		{"https://bmc.example.local:443", "bmc.example.local"},
		{"http://10.0.0.1/", "10.0.0.1"},
		{"", "default"},
	}
	for _, tc := range cases {
		got := hostIDFromEndpoint(tc.input)
		if got != tc.want {
			t.Errorf("hostIDFromEndpoint(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
