package redfish

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerTaskTools(s *mcp.Server, client Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-get-task",
			Description: "Gets task details by task URI or ID.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args TaskArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.TaskURI) == "" {
				return errorResult("task_uri is required"), nil, nil
			}
			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				task, err := c.GetTask(args.TaskURI)
				if err != nil {
					return nil, err
				}
				summary := fmt.Sprintf("Task %s: state=%s status=%s", task.ID, task.TaskState, task.TaskStatus)
				return successResultWithJSON(summary, task), nil
			})
		},
	)

	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "redfish-get-task-monitor",
			Description: "Polls a task monitor URI; optionally waits for completion with timeout and interval.",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, args TaskMonitorArgs) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(args.MonitorURI) == "" {
				return errorResult("monitor_uri is required"), nil, nil
			}

			wait := args.Wait != nil && *args.Wait
			waitTimeout := 2 * time.Minute
			pollInterval := 2 * time.Second
			if args.WaitTimeout != nil {
				if d, err := time.ParseDuration(*args.WaitTimeout); err == nil && d > 0 {
					waitTimeout = d
				}
			}
			if args.PollInterval != nil {
				if d, err := time.ParseDuration(*args.PollInterval); err == nil && d > 0 {
					pollInterval = d
				}
			}

			return executeTool(ctx, client, func(c Client) (*mcp.CallToolResult, error) {
				if !wait {
					res, err := c.GetTaskMonitor(args.MonitorURI)
					if err != nil {
						return nil, err
					}
					summary := fmt.Sprintf("Task monitor status: http=%d complete=%v", res.HTTPStatus, res.Complete)
					return successResultWithJSON(summary, res), nil
				}

				deadline := time.Now().Add(waitTimeout)
				var last *TaskMonitorResult
				for {
					res, err := c.GetTaskMonitor(args.MonitorURI)
					if err != nil {
						return nil, err
					}
					last = res
					if res.Complete {
						summary := fmt.Sprintf("Task monitor completed: http=%d", res.HTTPStatus)
						return successResultWithJSON(summary, res), nil
					}
					if time.Now().After(deadline) {
						summary := fmt.Sprintf("Task monitor wait timed out after %s", waitTimeout)
						return successResultWithJSON(summary, last), nil
					}
					select {
					case <-ctx.Done():
						return nil, ctx.Err()
					case <-time.After(pollInterval):
					}
				}
			})
		},
	)
}
