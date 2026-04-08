package redfish

import (
	"fmt"
	"strings"
)

// ValidateResetType checks if the given reset type is in the allowed list.
// If allowed is empty, all values are accepted (no constraint from service).
func ValidateResetType(resetType string, allowed []string) error {
	if len(allowed) == 0 {
		return nil
	}
	rt := strings.TrimSpace(resetType)
	for _, a := range allowed {
		if strings.EqualFold(strings.TrimSpace(a), rt) {
			return nil
		}
	}
	return fmt.Errorf("reset type %q not in allowable values %v", resetType, allowed)
}

// ValidateApplyTime checks if the requested apply-time is in the supported list.
// If supported is empty, the service has not advertised constraints.
func ValidateApplyTime(requested string, supported []string) error {
	if requested == "" || len(supported) == 0 {
		return nil
	}
	r := strings.TrimSpace(requested)
	for _, s := range supported {
		if strings.EqualFold(strings.TrimSpace(s), r) {
			return nil
		}
	}
	return fmt.Errorf("apply time %q not in supported values %v", requested, supported)
}

// ValidateActionTarget extracts the action target URI from a resource's Actions object.
// Returns the target URI or an error if the action is not found.
func ValidateActionTarget(resource map[string]interface{}, actionName string) (string, error) {
	actions := mapVal(resource, "Actions")
	if actions == nil {
		return "", fmt.Errorf("no Actions object on resource")
	}
	action := mapVal(actions, actionName)
	if action == nil {
		return "", fmt.Errorf("action %s not found in Actions", actionName)
	}
	target := strVal(action, "target")
	if target == "" {
		return "", fmt.Errorf("action %s has no target URI", actionName)
	}
	return target, nil
}

// ExtractAllowableValues extracts AllowableValues for a given property from ActionInfo.
func ExtractAllowableValues(actionInfo map[string]interface{}, paramName string) []string {
	params, ok := actionInfo["Parameters"].([]interface{})
	if !ok {
		return nil
	}
	for _, p := range params {
		pm, ok := p.(map[string]interface{})
		if !ok {
			continue
		}
		name := strVal(pm, "Name")
		if strings.EqualFold(name, paramName) {
			return stringSlice(pm, "AllowableValues")
		}
	}
	return nil
}

// ResolveActionURI resolves the correct action POST URI from a resource.
// Falls back to the resource URI + action path if Actions block is absent.
func ResolveActionURI(resourceURI string, resource map[string]interface{}, actionName string) string {
	if target, err := ValidateActionTarget(resource, actionName); err == nil {
		return target
	}
	return resourceURI
}
