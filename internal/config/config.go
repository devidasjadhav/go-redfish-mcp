package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var validTransports = map[string]bool{"stdio": true, "sse": true, "streamable": true}

// AppConfig is the raw config-file representation (YAML/JSON).
type AppConfig struct {
	RedfishEndpoint     *string `json:"redfish_endpoint" yaml:"redfish_endpoint"`
	Username            *string `json:"username" yaml:"username"`
	Password            *string `json:"password" yaml:"password"`
	SessionID           *string `json:"session_id" yaml:"session_id"`
	SessionToken        *string `json:"session_token" yaml:"session_token"`
	BasicAuth           *bool   `json:"basic_auth" yaml:"basic_auth"`
	InsecureSkipVerify  *bool   `json:"insecure_skip_verify" yaml:"insecure_skip_verify"`
	RequestTimeout      *string `json:"request_timeout" yaml:"request_timeout"`
	TLSHandshakeTimeout *string `json:"tls_handshake_timeout" yaml:"tls_handshake_timeout"`
	ReuseConnections    *bool   `json:"reuse_connections" yaml:"reuse_connections"`
	MaxConcurrentReqs   *int    `json:"max_concurrent_requests" yaml:"max_concurrent_requests"`
	Transport           *string `json:"transport" yaml:"transport"`
	MockMode            *bool   `json:"mock_mode" yaml:"mock_mode"`
	MockProfilePath     *string `json:"mock_profile_path" yaml:"mock_profile_path"`

	Hosts        []HostConfig        `json:"hosts" yaml:"hosts"`
	DefaultHost  *string             `json:"default_host" yaml:"default_host"`
	ActionPolicy *ActionPolicyConfig `json:"action_policy" yaml:"action_policy"`
}

// HostConfig defines a single Redfish endpoint in multi-host mode.
type HostConfig struct {
	ID                 string `json:"id" yaml:"id"`
	Endpoint           string `json:"endpoint" yaml:"endpoint"`
	Username           string `json:"username,omitempty" yaml:"username,omitempty"`
	Password           string `json:"password,omitempty" yaml:"password,omitempty"`
	SessionID          string `json:"session_id,omitempty" yaml:"session_id,omitempty"`
	SessionToken       string `json:"session_token,omitempty" yaml:"session_token,omitempty"`
	BasicAuth          bool   `json:"basic_auth,omitempty" yaml:"basic_auth,omitempty"`
	InsecureSkipVerify bool   `json:"insecure_skip_verify,omitempty" yaml:"insecure_skip_verify,omitempty"`
	RequestTimeout     string `json:"request_timeout,omitempty" yaml:"request_timeout,omitempty"`
}

// ActionPolicyConfig declares optional action-safety policy overrides from config.
type ActionPolicyConfig struct {
	ActionsEnabled    *bool   `json:"actions_enabled" yaml:"actions_enabled"`
	ActionAllowlist   *string `json:"action_allowlist" yaml:"action_allowlist"`
	ActionDenylist    *string `json:"action_denylist" yaml:"action_denylist"`
	ResourceAllowlist *string `json:"resource_allowlist" yaml:"resource_allowlist"`
	ResourceDenylist  *string `json:"resource_denylist" yaml:"resource_denylist"`
}

// RuntimeOptions is the fully-resolved runtime configuration after merge.
type RuntimeOptions struct {
	RedfishEndpoint     string
	Username            string
	Password            string
	SessionID           string
	SessionToken        string
	BasicAuth           bool
	InsecureSkipVerify  bool
	RequestTimeout      time.Duration
	TLSHandshakeTimeout time.Duration
	ReuseConnections    bool
	MaxConcurrentReqs   int
	Transport           string
	MockMode            bool
	MockProfilePath     string
}

// LoadAppConfig loads YAML/JSON app configuration from disk.
func LoadAppConfig(path string) (*AppConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	var cfg AppConfig
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			return nil, fmt.Errorf("failed to parse YAML config: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return nil, fmt.Errorf("failed to parse JSON config: %w", err)
		}
	default:
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			if err2 := json.Unmarshal(raw, &cfg); err2 != nil {
				return nil, fmt.Errorf("failed to parse config as YAML or JSON: %v | %v", err, err2)
			}
		}
	}

	return &cfg, nil
}

// ApplyConfigOverrides applies config-file values unless a CLI flag explicitly set them.
func ApplyConfigOverrides(cfg *AppConfig, setFlags map[string]bool, opts *RuntimeOptions) error {
	if cfg == nil || opts == nil {
		return nil
	}

	if cfg.RedfishEndpoint != nil && !setFlags["redfish-endpoint"] {
		opts.RedfishEndpoint = *cfg.RedfishEndpoint
	}
	if cfg.Username != nil && !setFlags["username"] {
		opts.Username = *cfg.Username
	}
	if cfg.Password != nil && !setFlags["password"] {
		opts.Password = *cfg.Password
	}
	if cfg.SessionID != nil && !setFlags["session-id"] {
		opts.SessionID = *cfg.SessionID
	}
	if cfg.SessionToken != nil && !setFlags["session-token"] {
		opts.SessionToken = *cfg.SessionToken
	}
	if cfg.BasicAuth != nil && !setFlags["basic-auth"] {
		opts.BasicAuth = *cfg.BasicAuth
	}
	if cfg.InsecureSkipVerify != nil && !setFlags["insecure"] {
		opts.InsecureSkipVerify = *cfg.InsecureSkipVerify
	}
	if cfg.ReuseConnections != nil && !setFlags["reuse-connections"] {
		opts.ReuseConnections = *cfg.ReuseConnections
	}
	if cfg.MaxConcurrentReqs != nil && !setFlags["max-concurrent-requests"] {
		opts.MaxConcurrentReqs = *cfg.MaxConcurrentReqs
	}
	if cfg.Transport != nil && !setFlags["transport"] {
		opts.Transport = *cfg.Transport
	}
	if cfg.MockMode != nil && !setFlags["mock-mode"] {
		opts.MockMode = *cfg.MockMode
	}
	if cfg.MockProfilePath != nil && !setFlags["mock-profile-path"] {
		opts.MockProfilePath = *cfg.MockProfilePath
	}

	if cfg.RequestTimeout != nil && !setFlags["request-timeout"] {
		v, err := time.ParseDuration(*cfg.RequestTimeout)
		if err != nil {
			return fmt.Errorf("invalid request_timeout %q: %w", *cfg.RequestTimeout, err)
		}
		opts.RequestTimeout = v
	}
	if cfg.TLSHandshakeTimeout != nil && !setFlags["tls-handshake-timeout"] {
		v, err := time.ParseDuration(*cfg.TLSHandshakeTimeout)
		if err != nil {
			return fmt.Errorf("invalid tls_handshake_timeout %q: %w", *cfg.TLSHandshakeTimeout, err)
		}
		opts.TLSHandshakeTimeout = v
	}

	return nil
}

// ValidateRuntimeOptions normalizes and validates resolved runtime settings.
func ValidateRuntimeOptions(opts *RuntimeOptions) error {
	if opts == nil {
		return nil
	}

	opts.Transport = strings.ToLower(strings.TrimSpace(opts.Transport))
	if opts.Transport == "" {
		opts.Transport = "streamable"
	}
	if !validTransports[opts.Transport] {
		return fmt.Errorf("invalid transport %q (expected stdio|sse|streamable)", opts.Transport)
	}

	if !opts.MockMode && strings.TrimSpace(opts.RedfishEndpoint) == "" {
		return fmt.Errorf("redfish endpoint is required (use --redfish-endpoint or enable --mock-mode)")
	}

	if opts.RequestTimeout == 0 {
		opts.RequestTimeout = 30 * time.Second
	}
	if opts.TLSHandshakeTimeout == 0 {
		opts.TLSHandshakeTimeout = 10 * time.Second
	}
	if opts.MaxConcurrentReqs <= 0 {
		opts.MaxConcurrentReqs = 4
	}

	return nil
}

// ActionPolicyOverrides holds resolved policy values for the redfish package.
type ActionPolicyOverrides struct {
	ActionsEnabled    *bool
	ActionAllowlist   *string
	ActionDenylist    *string
	ResourceAllowlist *string
	ResourceDenylist  *string
}

// ToActionPolicyOverrides converts config-file policy values into overrides.
func ToActionPolicyOverrides(cfg *AppConfig) *ActionPolicyOverrides {
	if cfg == nil || cfg.ActionPolicy == nil {
		return nil
	}

	return &ActionPolicyOverrides{
		ActionsEnabled:    cfg.ActionPolicy.ActionsEnabled,
		ActionAllowlist:   cfg.ActionPolicy.ActionAllowlist,
		ActionDenylist:    cfg.ActionPolicy.ActionDenylist,
		ResourceAllowlist: cfg.ActionPolicy.ResourceAllowlist,
		ResourceDenylist:  cfg.ActionPolicy.ResourceDenylist,
	}
}

// ToRedfishHosts converts config-file hosts to plain HostConfig slices.
func ToRedfishHosts(cfg *AppConfig) []HostConfig {
	if cfg == nil || len(cfg.Hosts) == 0 {
		return nil
	}
	out := make([]HostConfig, len(cfg.Hosts))
	for i, h := range cfg.Hosts {
		out[i] = HostConfig(h)
	}
	return out
}

// GetDefaultHost returns the configured default host ID.
func GetDefaultHost(cfg *AppConfig) string {
	if cfg == nil || cfg.DefaultHost == nil {
		return ""
	}
	return *cfg.DefaultHost
}
