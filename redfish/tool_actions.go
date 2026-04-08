package redfish

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerActionTools(s *mcp.Server, client Client, actionPolicy *ActionPolicy) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-reset-system",
			Description: "Resets a computer system using a Redfish reset type. This action is policy-gated.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args ResetSystemArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.SystemID) == "" || strings.TrimSpace(args.ResetType) == "" {
				return errorResult("system_id and reset_type are required"), nil, nil
			}
			target := "/redfish/v1/Systems/" + strings.TrimSpace(args.SystemID)
			if err := validatePolicy(actionPolicy, "reset", target); err != nil {
				AuditLog(AuditEntry{Tool: "redfish-reset-system", TargetURI: target, Action: "reset", Parameters: hashParams(args), Status: "rejected", Error: err.Error()})
				return errorResult(err.Error()), nil, nil
			}

			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				result, err := c.ResetSystem(args.SystemID, args.ResetType)
				if err != nil {
					AuditLog(AuditEntry{Tool: "redfish-reset-system", TargetURI: target, Action: "reset", Parameters: hashParams(args), Status: "error", Error: err.Error()})
					return nil, err
				}
				AuditLog(AuditEntry{Tool: "redfish-reset-system", TargetURI: target, Action: "reset", Parameters: hashParams(args), Status: "success", TaskURI: result.TaskURI})
				return asyncResultToToolResult("System reset", result), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-reset-manager",
			Description: "Resets a manager/BMC using a Redfish reset type. This action is policy-gated.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args ResetManagerArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.ManagerID) == "" || strings.TrimSpace(args.ResetType) == "" {
				return errorResult("manager_id and reset_type are required"), nil, nil
			}
			target := "/redfish/v1/Managers/" + strings.TrimSpace(args.ManagerID)
			if err := validatePolicy(actionPolicy, "reset", target); err != nil {
				AuditLog(AuditEntry{Tool: "redfish-reset-manager", TargetURI: target, Action: "reset", Parameters: hashParams(args), Status: "rejected", Error: err.Error()})
				return errorResult(err.Error()), nil, nil
			}

			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				result, err := c.ResetManager(args.ManagerID, args.ResetType)
				if err != nil {
					AuditLog(AuditEntry{Tool: "redfish-reset-manager", TargetURI: target, Action: "reset", Parameters: hashParams(args), Status: "error", Error: err.Error()})
					return nil, err
				}
				AuditLog(AuditEntry{Tool: "redfish-reset-manager", TargetURI: target, Action: "reset", Parameters: hashParams(args), Status: "success", TaskURI: result.TaskURI})
				return asyncResultToToolResult("Manager reset", result), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-set-system-boot",
			Description: "Sets system boot override target/options with optional If-Match ETag. This action is policy-gated.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args SetBootArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.SystemID) == "" || strings.TrimSpace(args.BootSourceOverrideTarget) == "" {
				return errorResult("system_id and boot_source are required"), nil, nil
			}
			target := "/redfish/v1/Systems/" + strings.TrimSpace(args.SystemID)
			if err := validatePolicy(actionPolicy, "boot", target); err != nil {
				AuditLog(AuditEntry{Tool: "redfish-set-system-boot", TargetURI: target, Action: "boot", Parameters: hashParams(args), Status: "rejected", Error: err.Error()})
				return errorResult(err.Error()), nil, nil
			}

			ifMatch := ""
			if args.IfMatch != nil {
				ifMatch = strings.TrimSpace(*args.IfMatch)
			}
			boot := BootOverride{Target: strings.TrimSpace(args.BootSourceOverrideTarget)}
			if args.BootSourceOverrideEnabled != nil {
				boot.Enabled = strings.TrimSpace(*args.BootSourceOverrideEnabled)
			}

			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				err := c.SetSystemBoot(args.SystemID, boot, ifMatch)
				if err != nil {
					AuditLog(AuditEntry{Tool: "redfish-set-system-boot", TargetURI: target, Action: "boot", Parameters: hashParams(args), Status: "error", Error: err.Error()})
					return nil, err
				}
				AuditLog(AuditEntry{Tool: "redfish-set-system-boot", TargetURI: target, Action: "boot", Parameters: hashParams(args), Status: "success"})
				return successResultWithJSON("System boot override updated", map[string]interface{}{"system_id": args.SystemID, "boot": boot, "if_match": ifMatch}), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-set-location-indicator",
			Description: "Toggles LocationIndicatorActive for system/chassis/manager resources. This action is policy-gated.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args LocationIndicatorArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.ResourceType) == "" || strings.TrimSpace(args.ResourceID) == "" {
				return errorResult("resource_type and resource_id are required"), nil, nil
			}
			resourceType := strings.ToLower(strings.TrimSpace(args.ResourceType))
			target := fmt.Sprintf("/redfish/v1/%s/%s", normalizeResourcePlural(resourceType), strings.TrimSpace(args.ResourceID))
			if err := validatePolicy(actionPolicy, "indicator", target); err != nil {
				AuditLog(AuditEntry{Tool: "redfish-set-location-indicator", TargetURI: target, Action: "indicator", Parameters: hashParams(args), Status: "rejected", Error: err.Error()})
				return errorResult(err.Error()), nil, nil
			}

			ifMatch := ""
			if args.IfMatch != nil {
				ifMatch = strings.TrimSpace(*args.IfMatch)
			}

			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				err := c.SetLocationIndicator(resourceType, args.ResourceID, args.Active, ifMatch)
				if err != nil {
					AuditLog(AuditEntry{Tool: "redfish-set-location-indicator", TargetURI: target, Action: "indicator", Parameters: hashParams(args), Status: "error", Error: err.Error()})
					return nil, err
				}
				AuditLog(AuditEntry{Tool: "redfish-set-location-indicator", TargetURI: target, Action: "indicator", Parameters: hashParams(args), Status: "success"})
				return successResultWithJSON("Location indicator updated", map[string]interface{}{"resource_type": resourceType, "resource_id": args.ResourceID, "active": args.Active, "if_match": ifMatch}), nil
			})
		},
	)
}

func validatePolicy(policy *ActionPolicy, action, target string) error {
	if policy == nil {
		return fmt.Errorf("action policy is not configured")
	}
	return policy.ValidateAction(action, target)
}

func normalizeResourcePlural(kind string) string {
	switch kind {
	case "system", "systems":
		return "Systems"
	case "manager", "managers":
		return "Managers"
	case "chassis":
		return "Chassis"
	default:
		return kind
	}
}

func asyncResultToToolResult(prefix string, result *AsyncResult) *mcp.CallToolResult {
	if result == nil {
		return successResult(prefix + " completed")
	}
	if result.Accepted {
		return successResultWithJSON(prefix+" accepted (async)", map[string]interface{}{
			"accepted":            true,
			"task_uri":            result.TaskURI,
			"task_monitor_uri":    result.TaskMonitorURI,
			"initial_http_status": result.InitialHTTPCode,
			"message":             result.Message,
		})
	}
	return successResultWithJSON(prefix+" completed", map[string]interface{}{
		"accepted":            false,
		"initial_http_status": result.InitialHTTPCode,
		"message":             result.Message,
	})
}
