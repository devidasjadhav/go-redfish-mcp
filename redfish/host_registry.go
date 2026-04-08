package redfish

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// HostConfig defines a single Redfish endpoint.
type HostConfig struct {
	ID                 string
	Endpoint           string
	Username           string
	Password           string
	SessionID          string
	SessionToken       string
	BasicAuth          bool
	InsecureSkipVerify bool
	RequestTimeout     string
}

// HostEntry pairs a host ID with its live Client.
type HostEntry struct {
	ID     string
	Client Client
}

// HostRegistry manages multiple Redfish clients keyed by host ID.
type HostRegistry struct {
	mu        sync.RWMutex
	entries   map[string]Client
	defaultID string
}

// NewHostRegistry creates a registry and connects to all configured hosts.
// If hosts list is empty, creates a single "default" entry from singleHostCfg.
func NewHostRegistry(hosts []HostConfig, singleHostCfg *ClientConfig, defaultHostID string, mockMode bool) (*HostRegistry, error) {
	reg := &HostRegistry{
		entries: make(map[string]Client),
	}

	if len(hosts) == 0 {
		var client Client
		var err error
		if mockMode {
			client = NewMockClient()
		} else {
			client, err = NewClient(singleHostCfg)
			if err != nil {
				return nil, fmt.Errorf("default host connect failed: %w", err)
			}
		}
		reg.entries["default"] = client
		reg.defaultID = "default"
		return reg, nil
	}

	for i := range hosts {
		h := &hosts[i]
		if h.ID == "" {
			h.ID = hostIDFromEndpoint(h.Endpoint)
		}
		if mockMode {
			reg.entries[h.ID] = NewMockClient()
			continue
		}
		cc := hostToClientConfig(h, singleHostCfg)
		client, err := NewClient(cc)
		if err != nil {
			for _, c := range reg.entries {
				_ = c.Close()
			}
			return nil, fmt.Errorf("host %q connect failed: %w", h.ID, err)
		}
		reg.entries[h.ID] = client
	}

	if defaultHostID != "" {
		reg.defaultID = defaultHostID
	} else {
		reg.defaultID = hosts[0].ID
	}

	return reg, nil
}

// Get returns the client for the given host ID, or the default if id is empty.
func (r *HostRegistry) Get(id string) (Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if id == "" {
		id = r.defaultID
	}
	c, ok := r.entries[id]
	if !ok {
		return nil, fmt.Errorf("host %q not found", id)
	}
	return c, nil
}

// DefaultID returns the default host identifier.
func (r *HostRegistry) DefaultID() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.defaultID
}

// Default returns the default host client.
func (r *HostRegistry) Default() (Client, error) {
	return r.Get("")
}

// List returns all host entries.
func (r *HostRegistry) List() []HostEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]HostEntry, 0, len(r.entries))
	for id, c := range r.entries {
		out = append(out, HostEntry{ID: id, Client: c})
	}
	return out
}

// IDs returns all registered host IDs.
func (r *HostRegistry) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.entries))
	for id := range r.entries {
		out = append(out, id)
	}
	return out
}

// Close closes all clients.
func (r *HostRegistry) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var firstErr error
	for id, c := range r.entries {
		if err := c.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		delete(r.entries, id)
	}
	return firstErr
}

func hostIDFromEndpoint(endpoint string) string {
	s := strings.TrimSpace(endpoint)
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimRight(s, "/")
	if idx := strings.Index(s, ":"); idx > 0 {
		s = s[:idx]
	}
	if s == "" {
		return "default"
	}
	return s
}

func hostToClientConfig(h *HostConfig, defaults *ClientConfig) *ClientConfig {
	timeout := defaults.RequestTimeout
	if h.RequestTimeout != "" {
		if d, err := time.ParseDuration(h.RequestTimeout); err == nil {
			timeout = d
		}
	}
	return &ClientConfig{
		Endpoint:           h.Endpoint,
		Username:           h.Username,
		Password:           h.Password,
		SessionID:          h.SessionID,
		SessionToken:       h.SessionToken,
		BasicAuth:          h.BasicAuth,
		InsecureSkipVerify: h.InsecureSkipVerify,
		RequestTimeout:     timeout,
	}
}
