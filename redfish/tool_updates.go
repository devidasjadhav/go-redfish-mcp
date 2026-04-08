package redfish

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerUpdateTools(s *mcp.Server, client Client, actionPolicy *ActionPolicy) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-simple-update",
			Description: "Triggers a Redfish SimpleUpdate workflow with optional targets and apply-time semantics. This action is policy-gated.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args SimpleUpdateArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.ImageURI) == "" {
				return errorResult("image_uri is required"), nil, nil
			}
			target := "/redfish/v1/UpdateService"
			if err := validatePolicy(actionPolicy, "update", target); err != nil {
				AuditLog(AuditEntry{Tool: "redfish-simple-update", TargetURI: target, Action: "update", Parameters: hashParams(args), Status: "rejected", Error: err.Error()})
				return errorResult(err.Error()), nil, nil
			}

			params := SimpleUpdateParams{ImageURI: strings.TrimSpace(args.ImageURI), Targets: args.Targets}
			if args.TransferProtocol != nil {
				params.TransferProtocol = strings.TrimSpace(*args.TransferProtocol)
			}
			if args.ForceUpdate != nil {
				params.ForceUpdate = *args.ForceUpdate
			}
			if args.OperationApplyTime != nil {
				params.OperationApplyTime = strings.TrimSpace(*args.OperationApplyTime)
			}

			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				result, err := c.SimpleUpdate(params)
				if err != nil {
					AuditLog(AuditEntry{Tool: "redfish-simple-update", TargetURI: target, Action: "update", Parameters: hashParams(args), Status: "error", Error: err.Error()})
					return nil, err
				}
				AuditLog(AuditEntry{Tool: "redfish-simple-update", TargetURI: target, Action: "update", Parameters: hashParams(args), Status: "success", TaskURI: result.TaskURI})
				return asyncResultToToolResult("Simple update", result), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-multipart-http-push-update",
			Description: "Uploads firmware using MultipartHttpPushUri workflow. This action is policy-gated.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args MultipartPushUpdateArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.FilePath) == "" {
				return errorResult("file_path is required"), nil, nil
			}
			target := "/redfish/v1/UpdateService"
			if err := validatePolicy(actionPolicy, "update", target); err != nil {
				AuditLog(AuditEntry{Tool: "redfish-multipart-http-push-update", TargetURI: target, Action: "update", Parameters: hashParams(args), Status: "rejected", Error: err.Error()})
				return errorResult(err.Error()), nil, nil
			}

			params := MultipartPushParams{FilePath: strings.TrimSpace(args.FilePath), Targets: args.Targets}
			if args.OperationApplyTime != nil {
				params.OperationApplyTime = strings.TrimSpace(*args.OperationApplyTime)
			}
			if args.ForceUpdate != nil {
				params.ForceUpdate = *args.ForceUpdate
			}

			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				result, err := c.MultipartHTTPPushUpdate(params)
				if err != nil {
					AuditLog(AuditEntry{Tool: "redfish-multipart-http-push-update", TargetURI: target, Action: "update", Parameters: hashParams(args), Status: "error", Error: err.Error()})
					return nil, err
				}
				AuditLog(AuditEntry{Tool: "redfish-multipart-http-push-update", TargetURI: target, Action: "update", Parameters: hashParams(args), Status: "success", TaskURI: result.TaskURI})
				return asyncResultToToolResult("Multipart push update", result), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-start-update",
			Description: "Starts staged Redfish update workflows. This action is policy-gated.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args StartUpdateArgs) (*mcp.CallToolResult, any, error) {
			target := "/redfish/v1/UpdateService"
			if err := validatePolicy(actionPolicy, "update", target); err != nil {
				AuditLog(AuditEntry{Tool: "redfish-start-update", TargetURI: target, Action: "update", Parameters: hashParams(args), Status: "rejected", Error: err.Error()})
				return errorResult(err.Error()), nil, nil
			}

			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				result, err := c.StartUpdate()
				if err != nil {
					AuditLog(AuditEntry{Tool: "redfish-start-update", TargetURI: target, Action: "update", Parameters: hashParams(args), Status: "error", Error: err.Error()})
					return nil, err
				}
				AuditLog(AuditEntry{Tool: "redfish-start-update", TargetURI: target, Action: "update", Parameters: hashParams(args), Status: "success", TaskURI: result.TaskURI})
				return asyncResultToToolResult("Start update", result), nil
			})
		},
	)
}
