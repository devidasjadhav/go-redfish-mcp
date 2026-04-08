package redfish

import "testing"

func TestActionPolicyDisabledByDefault(t *testing.T) {
	t.Setenv(envActionsEnabled, "")
	p, err := LoadActionPolicy(nil)
	if err != nil {
		t.Fatalf("LoadActionPolicy failed: %v", err)
	}
	if p.Enabled() {
		t.Fatal("expected policy disabled by default")
	}
	if err := p.ValidateAction("reset", "/redfish/v1/Systems/System.1"); err == nil {
		t.Fatal("expected validation error when policy disabled")
	}
}

func TestActionPolicyEnabledNoListsAllowsAll(t *testing.T) {
	t.Setenv(envActionsEnabled, "true")
	p, err := LoadActionPolicy(nil)
	if err != nil {
		t.Fatalf("LoadActionPolicy failed: %v", err)
	}
	if err := p.ValidateAction("reset", "/redfish/v1/Systems/System.1"); err != nil {
		t.Fatalf("expected allow, got: %v", err)
	}
}

func TestActionPolicyDenylistOverridesAllowlist(t *testing.T) {
	t.Setenv(envActionsEnabled, "true")
	t.Setenv(envActionAllowlist, "reset,boot")
	t.Setenv(envActionDenylist, "reset")
	p, err := LoadActionPolicy(nil)
	if err != nil {
		t.Fatalf("LoadActionPolicy failed: %v", err)
	}
	if err := p.ValidateAction("reset", "/redfish/v1/Systems/System.1"); err == nil {
		t.Fatal("expected reset to be denied")
	}
}

func TestActionPolicyResourcePrefixMatching(t *testing.T) {
	t.Setenv(envActionsEnabled, "true")
	t.Setenv(envResourceAllowlist, "/redfish/v1/Systems")
	p, err := LoadActionPolicy(nil)
	if err != nil {
		t.Fatalf("LoadActionPolicy failed: %v", err)
	}
	if err := p.ValidateAction("reset", "/redfish/v1/Systems/System.1"); err != nil {
		t.Fatalf("expected systems prefix to allow resource: %v", err)
	}
	if err := p.ValidateAction("reset", "/redfish/v1/Managers/BMC.1"); err == nil {
		t.Fatal("expected manager resource to be rejected")
	}
}

func TestActionPolicyActionMatching(t *testing.T) {
	t.Setenv(envActionsEnabled, "true")
	t.Setenv(envActionAllowlist, "boot")
	p, err := LoadActionPolicy(nil)
	if err != nil {
		t.Fatalf("LoadActionPolicy failed: %v", err)
	}
	if err := p.ValidateAction("boot", "/redfish/v1/Systems/System.1"); err != nil {
		t.Fatalf("expected boot action allowed: %v", err)
	}
	if err := p.ValidateAction("reset", "/redfish/v1/Systems/System.1"); err == nil {
		t.Fatal("expected reset action to be rejected")
	}
}
