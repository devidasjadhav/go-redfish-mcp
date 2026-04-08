package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/devidasjadhav/go-redfish-mcp/internal/config"
	"github.com/devidasjadhav/go-redfish-mcp/internal/logx"
	"github.com/devidasjadhav/go-redfish-mcp/internal/mcpserver"
	"github.com/devidasjadhav/go-redfish-mcp/redfish"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var version = "dev"

func main() {
	logx.ConfigureStderr()

	cfgPath := flag.String("config", "", "Path to YAML/JSON config file")
	redfishEndpoint := flag.String("redfish-endpoint", envString("REDFISH_ENDPOINT", ""), "Redfish service endpoint URL")
	username := flag.String("username", envString("REDFISH_USERNAME", ""), "Redfish username")
	password := flag.String("password", envString("REDFISH_PASSWORD", ""), "Redfish password")
	sessionID := flag.String("session-id", envString("REDFISH_SESSION_ID", ""), "Pre-existing Redfish session ID")
	sessionToken := flag.String("session-token", envString("REDFISH_SESSION_TOKEN", ""), "Pre-existing Redfish session token")
	basicAuth := flag.Bool("basic-auth", false, "Use basic auth instead of Redfish session auth")
	insecure := flag.Bool("insecure", envBool("REDFISH_INSECURE", false), "Skip TLS certificate validation")
	requestTimeout := flag.Duration("request-timeout", 30*time.Second, "HTTP request timeout")
	tlsHandshakeTimeout := flag.Duration("tls-handshake-timeout", 10*time.Second, "TLS handshake timeout")
	reuseConnections := flag.Bool("reuse-connections", true, "Reuse HTTP connections")
	maxConcurrentRequests := flag.Int("max-concurrent-requests", 4, "Maximum concurrent Redfish requests")
	transport := flag.String("transport", "streamable", "MCP transport: stdio|sse|streamable")
	mockMode := flag.Bool("mock-mode", false, "Enable deterministic mock mode")
	mockProfilePath := flag.String("mock-profile-path", "", "Optional mock profile path")
	showVersion := flag.Bool("version", false, "Print version and exit")

	flag.Parse()

	opts := &config.RuntimeOptions{
		RedfishEndpoint:     strings.TrimSpace(*redfishEndpoint),
		Username:            strings.TrimSpace(*username),
		Password:            *password,
		SessionID:           strings.TrimSpace(*sessionID),
		SessionToken:        strings.TrimSpace(*sessionToken),
		BasicAuth:           *basicAuth,
		InsecureSkipVerify:  *insecure,
		RequestTimeout:      *requestTimeout,
		TLSHandshakeTimeout: *tlsHandshakeTimeout,
		ReuseConnections:    *reuseConnections,
		MaxConcurrentReqs:   *maxConcurrentRequests,
		Transport:           strings.TrimSpace(*transport),
		MockMode:            *mockMode,
		MockProfilePath:     strings.TrimSpace(*mockProfilePath),
	}

	setFlags := map[string]bool{}
	flag.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	var fileCfg *config.AppConfig
	var err error
	if strings.TrimSpace(*cfgPath) != "" {
		fileCfg, err = config.LoadAppConfig(*cfgPath)
		if err != nil {
			fatalf("failed to load config: %v", err)
		}
		if err := config.ApplyConfigOverrides(fileCfg, setFlags, opts); err != nil {
			fatalf("failed to apply config overrides: %v", err)
		}
	}

	if err := config.ValidateRuntimeOptions(opts); err != nil {
		fatalf("invalid runtime options: %v", err)
	}

	if *showVersion {
		fmt.Println(version)
		return
	}

	policy, err := redfish.LoadActionPolicy(config.ToActionPolicyOverrides(fileCfg))
	if err != nil {
		fatalf("failed to load action policy: %v", err)
	}

	log.Printf("starting redfish-mcp-server version=%s transport=%s mock_mode=%v", version, opts.Transport, opts.MockMode)
	if opts.InsecureSkipVerify {
		log.Printf("WARNING: insecure TLS mode enabled (certificate verification disabled)")
	}
	if os.Geteuid() == 0 {
		log.Printf("WARNING: server is running as root")
	}
	if policy.Enabled() && !policy.HasAllowlist() {
		log.Printf("WARNING: action policy enabled without allowlist (all actions permitted except denylist)")
	}
	log.Printf("action policy enabled=%v has_allowlist=%v", policy.Enabled(), policy.HasAllowlist())

	var client redfish.Client
	if opts.MockMode {
		client = redfish.NewMockClient()
	} else {
		client, err = redfish.NewClient(&redfish.ClientConfig{
			Endpoint:            opts.RedfishEndpoint,
			Username:            opts.Username,
			Password:            opts.Password,
			SessionID:           opts.SessionID,
			SessionToken:        opts.SessionToken,
			BasicAuth:           opts.BasicAuth,
			InsecureSkipVerify:  opts.InsecureSkipVerify,
			RequestTimeout:      opts.RequestTimeout,
			TLSHandshakeTimeout: opts.TLSHandshakeTimeout,
			ReuseConnections:    opts.ReuseConnections,
			MaxConcurrentReqs:   opts.MaxConcurrentReqs,
		})
		if err != nil {
			fatalf("failed to create Redfish client: %v", err)
		}
	}
	defer func() {
		if cerr := client.Close(); cerr != nil {
			log.Printf("client close error: %v", cerr)
		}
	}()

	s := mcp.NewServer(&mcp.Implementation{Name: "redfish-mcp-server", Version: version}, nil)
	redfish.RegisterTools(s, client, policy)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := mcpserver.Run(ctx, opts.Transport, s, version); err != nil {
		fatalf("runtime error: %v", err)
	}
}

func envString(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func envBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func fatalf(format string, args ...interface{}) {
	log.Printf("ERROR: "+format, args...)
	os.Exit(1)
}
