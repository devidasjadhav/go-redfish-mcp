package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadAppConfigYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := `
redfish_endpoint: "https://192.168.1.100"
username: "admin"
password: "secret"
transport: "stdio"
mock_mode: true
`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadAppConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.RedfishEndpoint == nil || *cfg.RedfishEndpoint != "https://192.168.1.100" {
		t.Fatalf("expected endpoint to be parsed")
	}
	if cfg.MockMode == nil || !*cfg.MockMode {
		t.Fatalf("expected mock_mode true")
	}
}

func TestLoadAppConfigJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	data := `{"redfish_endpoint":"https://10.0.0.1","username":"root"}`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadAppConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.RedfishEndpoint == nil || *cfg.RedfishEndpoint != "https://10.0.0.1" {
		t.Fatalf("expected endpoint from JSON")
	}
}

func TestApplyConfigOverridesRespectsFlagPrecedence(t *testing.T) {
	cfg := &AppConfig{
		RedfishEndpoint: ptr("https://config-host"),
		Username:        ptr("config-user"),
		Transport:       ptr("stdio"),
		RequestTimeout:  ptr("5s"),
	}

	opts := &RuntimeOptions{
		RedfishEndpoint: "https://flag-host",
		Username:        "flag-user",
		Transport:       "streamable",
		RequestTimeout:  30 * time.Second,
	}

	// Simulate --redfish-endpoint was explicitly set on CLI
	err := ApplyConfigOverrides(cfg, map[string]bool{"redfish-endpoint": true}, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if opts.RedfishEndpoint != "https://flag-host" {
		t.Fatalf("expected CLI flag value to win for endpoint, got %q", opts.RedfishEndpoint)
	}
	if opts.Username != "config-user" {
		t.Fatalf("expected config to set username, got %q", opts.Username)
	}
	if opts.Transport != "stdio" {
		t.Fatalf("expected config to set transport, got %q", opts.Transport)
	}
	if opts.RequestTimeout != 5*time.Second {
		t.Fatalf("expected config to set timeout, got %v", opts.RequestTimeout)
	}
}

func TestApplyConfigOverridesInvalidDuration(t *testing.T) {
	cfg := &AppConfig{RequestTimeout: ptr("nope")}
	opts := &RuntimeOptions{}

	err := ApplyConfigOverrides(cfg, map[string]bool{}, opts)
	if err == nil {
		t.Fatalf("expected invalid duration to fail")
	}
}

func TestValidateRuntimeOptionsMockModeAllowsEmptyEndpoint(t *testing.T) {
	opts := &RuntimeOptions{MockMode: true}
	if err := ValidateRuntimeOptions(opts); err != nil {
		t.Fatalf("mock mode should accept empty endpoint: %v", err)
	}
	if opts.Transport != "streamable" {
		t.Fatalf("expected default transport, got %q", opts.Transport)
	}
}

func TestValidateRuntimeOptionsRejectsEmptyEndpoint(t *testing.T) {
	opts := &RuntimeOptions{}
	if err := ValidateRuntimeOptions(opts); err == nil {
		t.Fatalf("expected error for missing endpoint without mock mode")
	}
}

func TestValidateRuntimeOptionsDefaults(t *testing.T) {
	opts := &RuntimeOptions{MockMode: true}
	if err := ValidateRuntimeOptions(opts); err != nil {
		t.Fatal(err)
	}
	if opts.RequestTimeout != 30*time.Second {
		t.Fatalf("expected default request timeout 30s, got %v", opts.RequestTimeout)
	}
	if opts.TLSHandshakeTimeout != 10*time.Second {
		t.Fatalf("expected default TLS timeout 10s, got %v", opts.TLSHandshakeTimeout)
	}
	if opts.MaxConcurrentReqs != 4 {
		t.Fatalf("expected default max concurrent 4, got %d", opts.MaxConcurrentReqs)
	}
}

func TestValidateRuntimeOptionsInvalidTransport(t *testing.T) {
	opts := &RuntimeOptions{MockMode: true, Transport: "grpc"}
	if err := ValidateRuntimeOptions(opts); err == nil {
		t.Fatalf("expected error for invalid transport")
	}
}

func TestToActionPolicyOverrides(t *testing.T) {
	cfg := &AppConfig{
		ActionPolicy: &ActionPolicyConfig{
			ActionsEnabled:    ptr(true),
			ActionAllowlist:   ptr("reset,boot"),
			ResourceAllowlist: ptr("/redfish/v1/Systems"),
		},
	}

	overrides := ToActionPolicyOverrides(cfg)
	if overrides == nil {
		t.Fatal("expected non-nil overrides")
	}
	if overrides.ActionsEnabled == nil || !*overrides.ActionsEnabled {
		t.Fatal("expected actions_enabled true")
	}
	if overrides.ActionAllowlist == nil || *overrides.ActionAllowlist != "reset,boot" {
		t.Fatal("expected action allowlist to be propagated")
	}
	if overrides.ResourceAllowlist == nil || *overrides.ResourceAllowlist != "/redfish/v1/Systems" {
		t.Fatal("expected resource allowlist to be propagated")
	}
}

func ptr[T any](v T) *T {
	return &v
}
