package redfish

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerInventoryToolsImpl(s *mcp.Server, client Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-get-service-root",
			Description: "Returns the Redfish service root including vendor, product, version, UUID, and protocol features supported by the BMC.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args EmptyArgs) (*mcp.CallToolResult, any, error) {
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				root, err := c.ServiceRoot()
				if err != nil {
					return nil, err
				}
				summary := fmt.Sprintf("Service Root: %s %s (Redfish %s)", root.Vendor, root.Product, root.RedfishVersion)
				return successResultWithJSON(summary, root), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-list-systems",
			Description: "Lists all computer systems with their ID, name, power state, and health status.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args EmptyArgs) (*mcp.CallToolResult, any, error) {
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				systems, err := c.Systems()
				if err != nil {
					return nil, err
				}
				var lines []string
				for _, s := range systems {
					lines = append(lines, fmt.Sprintf("- %s: %s [power=%s, health=%s]", s.ID, s.Name, s.PowerState, s.Health))
				}
				summary := fmt.Sprintf("Found %d system(s):\n%s", len(systems), strings.Join(lines, "\n"))
				return successResultWithJSON(summary, systems), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-get-system",
			Description: "Returns detailed information about a specific computer system including hardware, boot config, processor/memory summary, and allowed reset types.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args SystemIDArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.SystemID) == "" {
				return errorResult("system_id is required"), nil, nil
			}
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				sys, err := c.GetSystem(args.SystemID)
				if err != nil {
					return nil, err
				}
				summary := fmt.Sprintf("System %s: %s %s [power=%s, health=%s]", sys.ID, sys.Manufacturer, sys.Model, sys.PowerState, sys.Health)
				return successResultWithJSON(summary, sys), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-list-managers",
			Description: "Lists all BMC/manager instances with their ID, name, type, and health status.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args EmptyArgs) (*mcp.CallToolResult, any, error) {
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				managers, err := c.Managers()
				if err != nil {
					return nil, err
				}
				var lines []string
				for _, m := range managers {
					lines = append(lines, fmt.Sprintf("- %s: %s [type=%s, health=%s]", m.ID, m.Name, m.Type, m.Health))
				}
				summary := fmt.Sprintf("Found %d manager(s):\n%s", len(managers), strings.Join(lines, "\n"))
				return successResultWithJSON(summary, managers), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-get-manager",
			Description: "Returns detailed information about a specific manager/BMC including firmware version, health, and allowed reset types.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args ManagerIDArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.ManagerID) == "" {
				return errorResult("manager_id is required"), nil, nil
			}
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				mgr, err := c.GetManager(args.ManagerID)
				if err != nil {
					return nil, err
				}
				summary := fmt.Sprintf("Manager %s: %s [fw=%s, health=%s]", mgr.ID, mgr.Name, mgr.FirmwareVersion, mgr.Health)
				return successResultWithJSON(summary, mgr), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-list-chassis",
			Description: "Lists all chassis with their ID, name, type, and health status.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args EmptyArgs) (*mcp.CallToolResult, any, error) {
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				chassis, err := c.Chassis()
				if err != nil {
					return nil, err
				}
				var lines []string
				for _, ch := range chassis {
					lines = append(lines, fmt.Sprintf("- %s: %s [type=%s, health=%s]", ch.ID, ch.Name, ch.Type, ch.Health))
				}
				summary := fmt.Sprintf("Found %d chassis:\n%s", len(chassis), strings.Join(lines, "\n"))
				return successResultWithJSON(summary, chassis), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-get-update-service",
			Description: "Returns update service details including push URIs, multipart support, and supported transfer protocols.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args EmptyArgs) (*mcp.CallToolResult, any, error) {
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				us, err := c.UpdateService()
				if err != nil {
					return nil, err
				}
				summary := fmt.Sprintf("Update Service: enabled=%v, multipart=%v", us.ServiceEnabled, us.MultipartSupported)
				return successResultWithJSON(summary, us), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-list-firmware-inventory",
			Description: "Lists firmware inventory items with version, updateability, and manufacturer.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args EmptyArgs) (*mcp.CallToolResult, any, error) {
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				items, err := c.FirmwareInventory()
				if err != nil {
					return nil, err
				}
				var lines []string
				for _, item := range items {
					lines = append(lines, fmt.Sprintf("- %s: %s v%s [updateable=%v]", item.ID, item.Name, item.Version, item.Updateable))
				}
				summary := fmt.Sprintf("Found %d firmware item(s):\n%s", len(items), strings.Join(lines, "\n"))
				return successResultWithJSON(summary, items), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-list-software-inventory",
			Description: "Lists software inventory items with version and updateability.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args EmptyArgs) (*mcp.CallToolResult, any, error) {
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				items, err := c.SoftwareInventory()
				if err != nil {
					return nil, err
				}
				var lines []string
				for _, item := range items {
					lines = append(lines, fmt.Sprintf("- %s: %s v%s [updateable=%v]", item.ID, item.Name, item.Version, item.Updateable))
				}
				summary := fmt.Sprintf("Found %d software item(s):\n%s", len(items), strings.Join(lines, "\n"))
				return successResultWithJSON(summary, items), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-list-log-services",
			Description: "Lists log services for a system, manager, or chassis.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args LogServicesArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.ParentType) == "" || strings.TrimSpace(args.ParentID) == "" {
				return errorResult("parent_type and parent_id are required"), nil, nil
			}
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				services, err := c.LogServices(args.ParentType, args.ParentID)
				if err != nil {
					return nil, err
				}
				var lines []string
				for _, svc := range services {
					lines = append(lines, fmt.Sprintf("- %s: %s [enabled=%v, entries=%d]", svc.ID, svc.Name, svc.Enabled, svc.EntryCount))
				}
				summary := fmt.Sprintf("Found %d log service(s):\n%s", len(services), strings.Join(lines, "\n"))
				return successResultWithJSON(summary, services), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-read-log-entries",
			Description: "Reads log entries from a specific log service with pagination support (top/skip). Returns entries with severity, timestamp, message, and continuation link.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args LogEntriesArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.ParentType) == "" || strings.TrimSpace(args.ParentID) == "" || strings.TrimSpace(args.LogServiceID) == "" {
				return errorResult("parent_type, parent_id, and log_service_id are required"), nil, nil
			}
			top := 0
			if args.Top != nil {
				top = *args.Top
			}
			skip := 0
			if args.Skip != nil {
				skip = *args.Skip
			}
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				result, err := c.LogEntries(args.ParentType, args.ParentID, args.LogServiceID, top, skip)
				if err != nil {
					return nil, err
				}
				summary := fmt.Sprintf("Log entries: %d returned, %d total", len(result.Entries), result.TotalCount)
				if result.NextLink != "" {
					summary += fmt.Sprintf(" (more at: %s)", result.NextLink)
				}
				return successResultWithJSON(summary, result), nil
			})
		},
	)
}
