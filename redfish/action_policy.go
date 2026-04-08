package redfish

import (
	"fmt"
	"os"
	"strings"
)

const (
	envActionsEnabled    = "REDFISH_ACTIONS_ENABLED"
	envActionAllowlist   = "REDFISH_ACTION_ALLOWLIST"
	envActionDenylist    = "REDFISH_ACTION_DENYLIST"
	envResourceAllowlist = "REDFISH_RESOURCE_ALLOWLIST"
	envResourceDenylist  = "REDFISH_RESOURCE_DENYLIST"
)

// ActionPolicy defines guardrails for mutating operations.
type ActionPolicy struct {
	enabled           bool
	actionAllowlist   []string
	actionDenylist    []string
	resourceAllowlist []string
	resourceDenylist  []string
}

// ActionPolicyOverrides contains optional config-file policy values.
type ActionPolicyOverrides struct {
	ActionsEnabled    *bool
	ActionAllowlist   *string
	ActionDenylist    *string
	ResourceAllowlist *string
	ResourceDenylist  *string
}

// LoadActionPolicy loads policy from environment with optional config fallbacks.
func LoadActionPolicy(overrides *ActionPolicyOverrides) (*ActionPolicy, error) {
	p := &ActionPolicy{}

	p.enabled = false
	if overrides != nil && overrides.ActionsEnabled != nil {
		p.enabled = *overrides.ActionsEnabled
	}
	if v, ok := getenvBool(envActionsEnabled); ok {
		p.enabled = v
	}

	if overrides != nil && overrides.ActionAllowlist != nil {
		p.actionAllowlist = normalizeActionList(splitCSV(*overrides.ActionAllowlist))
	}
	if v, ok := os.LookupEnv(envActionAllowlist); ok {
		p.actionAllowlist = normalizeActionList(splitCSV(v))
	}

	if overrides != nil && overrides.ActionDenylist != nil {
		p.actionDenylist = normalizeActionList(splitCSV(*overrides.ActionDenylist))
	}
	if v, ok := os.LookupEnv(envActionDenylist); ok {
		p.actionDenylist = normalizeActionList(splitCSV(v))
	}

	if overrides != nil && overrides.ResourceAllowlist != nil {
		p.resourceAllowlist = splitCSV(*overrides.ResourceAllowlist)
	}
	if v, ok := os.LookupEnv(envResourceAllowlist); ok {
		p.resourceAllowlist = splitCSV(v)
	}

	if overrides != nil && overrides.ResourceDenylist != nil {
		p.resourceDenylist = splitCSV(*overrides.ResourceDenylist)
	}
	if v, ok := os.LookupEnv(envResourceDenylist); ok {
		p.resourceDenylist = splitCSV(v)
	}

	return p, nil
}

// Enabled returns whether mutation actions are enabled.
func (p *ActionPolicy) Enabled() bool {
	if p == nil {
		return false
	}
	return p.enabled
}

// HasAllowlist returns true if action/resource allowlists are configured.
func (p *ActionPolicy) HasAllowlist() bool {
	if p == nil {
		return false
	}
	return len(p.actionAllowlist) > 0 || len(p.resourceAllowlist) > 0
}

// ValidateAction checks whether an action is allowed for the resource.
func (p *ActionPolicy) ValidateAction(actionType string, resourceURI string) error {
	if !p.Enabled() {
		return fmt.Errorf("mutating actions are disabled by policy")
	}

	action := strings.ToLower(strings.TrimSpace(actionType))
	resource := strings.TrimSpace(resourceURI)

	if containsString(p.actionDenylist, action) {
		return fmt.Errorf("action %q is denied by action denylist", actionType)
	}
	if resourceMatches(resource, p.resourceDenylist) {
		return fmt.Errorf("resource %q is denied by resource denylist", resourceURI)
	}

	if len(p.actionAllowlist) > 0 && !containsString(p.actionAllowlist, action) {
		return fmt.Errorf("action %q is not in action allowlist", actionType)
	}
	if len(p.resourceAllowlist) > 0 && !resourceMatches(resource, p.resourceAllowlist) {
		return fmt.Errorf("resource %q is not in resource allowlist", resourceURI)
	}

	return nil
}

func getenvBool(key string) (bool, bool) {
	raw, ok := os.LookupEnv(key)
	if !ok {
		return false, false
	}
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}

func normalizeActionList(list []string) []string {
	out := make([]string, 0, len(list))
	for _, item := range list {
		item = strings.ToLower(strings.TrimSpace(item))
		if item == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

func containsString(list []string, needle string) bool {
	for _, item := range list {
		if item == needle {
			return true
		}
	}
	return false
}

func resourceMatches(resource string, patterns []string) bool {
	for _, p := range patterns {
		if resource == p || strings.HasPrefix(resource, p) {
			return true
		}
	}
	return false
}
