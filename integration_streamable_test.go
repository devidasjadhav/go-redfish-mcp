//go:build integration

package main

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/devidasjadhav/go-redfish-mcp/internal/mcpserver"
	"github.com/devidasjadhav/go-redfish-mcp/redfish"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStreamableIntegrationHealth(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server := mcp.NewServer(&mcp.Implementation{Name: "integration-server", Version: "0.0.1"}, nil)
	policy, _ := redfish.LoadActionPolicy(&redfish.ActionPolicyOverrides{ActionsEnabled: boolPtrIntegration(true)})
	redfish.RegisterTools(server, redfish.NewMockClient(), policy)

	go func() {
		_ = mcpserver.Run(ctx, "streamable", server, "0.0.1")
	}()

	deadline := time.Now().Add(3 * time.Second)
	for {
		resp, err := http.Get("http://127.0.0.1:8080/health")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("health endpoint did not become ready in time")
		}
		time.Sleep(100 * time.Millisecond)
	}
}
