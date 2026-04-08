package redfish

import "testing"

func TestValidateResetType(t *testing.T) {
	allowed := []string{"On", "ForceOff", "GracefulShutdown", "ForceRestart"}

	if err := ValidateResetType("ForceRestart", allowed); err != nil {
		t.Fatalf("expected ForceRestart allowed: %v", err)
	}
	if err := ValidateResetType("forceoff", allowed); err != nil {
		t.Fatalf("expected case-insensitive match: %v", err)
	}
	if err := ValidateResetType("Nmi", allowed); err == nil {
		t.Fatal("expected Nmi to be rejected")
	}
	if err := ValidateResetType("ForceRestart", nil); err != nil {
		t.Fatal("expected nil allowed to accept all")
	}
}

func TestValidateApplyTime(t *testing.T) {
	supported := []string{"Immediate", "OnReset", "AtMaintenanceWindowStart"}

	if err := ValidateApplyTime("Immediate", supported); err != nil {
		t.Fatalf("expected Immediate allowed: %v", err)
	}
	if err := ValidateApplyTime("", supported); err != nil {
		t.Fatal("expected empty to skip validation")
	}
	if err := ValidateApplyTime("OnReset", nil); err != nil {
		t.Fatal("expected nil supported to skip")
	}
	if err := ValidateApplyTime("Invalid", supported); err == nil {
		t.Fatal("expected Invalid to be rejected")
	}
}

func TestValidateActionTarget(t *testing.T) {
	resource := map[string]interface{}{
		"Actions": map[string]interface{}{
			"#ComputerSystem.Reset": map[string]interface{}{
				"target": "/redfish/v1/Systems/1/Actions/ComputerSystem.Reset",
			},
		},
	}

	target, err := ValidateActionTarget(resource, "#ComputerSystem.Reset")
	if err != nil {
		t.Fatalf("expected target found: %v", err)
	}
	if target != "/redfish/v1/Systems/1/Actions/ComputerSystem.Reset" {
		t.Fatalf("unexpected target: %s", target)
	}

	_, err = ValidateActionTarget(resource, "#ComputerSystem.Missing")
	if err == nil {
		t.Fatal("expected error for missing action")
	}

	noActions := map[string]interface{}{"Id": "1"}
	_, err = ValidateActionTarget(noActions, "#ComputerSystem.Reset")
	if err == nil {
		t.Fatal("expected error when no Actions object")
	}
}

func TestExtractAllowableValues(t *testing.T) {
	info := map[string]interface{}{
		"Parameters": []interface{}{
			map[string]interface{}{
				"Name":            "ResetType",
				"AllowableValues": []interface{}{"On", "ForceOff", "ForceRestart"},
			},
		},
	}

	vals := ExtractAllowableValues(info, "ResetType")
	if len(vals) != 3 {
		t.Fatalf("expected 3 values, got %d", len(vals))
	}

	vals = ExtractAllowableValues(info, "Nonexistent")
	if vals != nil {
		t.Fatal("expected nil for nonexistent param")
	}
}

func TestResolveActionURI(t *testing.T) {
	resource := map[string]interface{}{
		"Actions": map[string]interface{}{
			"#ComputerSystem.Reset": map[string]interface{}{
				"target": "/redfish/v1/Systems/1/Actions/ComputerSystem.Reset",
			},
		},
	}

	uri := ResolveActionURI("/redfish/v1/Systems/1", resource, "#ComputerSystem.Reset")
	if uri != "/redfish/v1/Systems/1/Actions/ComputerSystem.Reset" {
		t.Fatalf("expected resolved target, got %s", uri)
	}

	empty := map[string]interface{}{}
	uri = ResolveActionURI("/redfish/v1/Systems/1", empty, "#ComputerSystem.Reset")
	if uri != "/redfish/v1/Systems/1" {
		t.Fatalf("expected fallback to resource URI, got %s", uri)
	}
}
