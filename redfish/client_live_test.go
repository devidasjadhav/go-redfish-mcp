package redfish

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLiveClientSessionLoginLogout(t *testing.T) {
	loginCalled := false
	logoutCalled := false

	mux := http.NewServeMux()
	mux.HandleFunc("/redfish/v1/SessionService/Sessions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			loginCalled = true
			w.Header().Set("X-Auth-Token", "test-session-token-123")
			w.Header().Set("Location", "/redfish/v1/SessionService/Sessions/test-session")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]string{"Id": "test-session"})
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
	mux.HandleFunc("/redfish/v1/SessionService/Sessions/test-session", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			logoutCalled = true
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
	mux.HandleFunc("/redfish/v1", func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Auth-Token")
		if token != "test-session-token-123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"Id":             "RootService",
			"Name":           "Root Service",
			"RedfishVersion": "1.23.1",
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client, err := NewClient(&ClientConfig{
		Endpoint:       server.URL,
		Username:       "admin",
		Password:       "secret",
		RequestTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	if !loginCalled {
		t.Fatal("expected session login to be called")
	}

	root, err := client.ServiceRoot()
	if err != nil {
		t.Fatalf("ServiceRoot failed: %v", err)
	}
	if root.RedfishVersion != "1.23.1" {
		t.Fatalf("expected RedfishVersion 1.23.1, got %s", root.RedfishVersion)
	}

	if err := client.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if !logoutCalled {
		t.Fatal("expected session logout to be called on Close")
	}
}

func TestLiveClientRetryOnTransientFailure(t *testing.T) {
	attempts := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/redfish/v1", func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, `{"error":{"message":"temporarily unavailable"}}`)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"Id":             "RootService",
			"RedfishVersion": "1.23.1",
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client, err := NewClient(&ClientConfig{
		Endpoint:       server.URL,
		BasicAuth:      true,
		Username:       "admin",
		Password:       "secret",
		RequestTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	root, err := client.ServiceRoot()
	if err != nil {
		t.Fatalf("ServiceRoot should succeed after retries, got: %v", err)
	}
	if root.RedfishVersion != "1.23.1" {
		t.Fatalf("expected 1.23.1, got %s", root.RedfishVersion)
	}
	if attempts < 3 {
		t.Fatalf("expected at least 3 attempts, got %d", attempts)
	}
}

func TestLiveClientRetryExhausted(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/redfish/v1", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, `{"error":"bad gateway"}`)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client, err := NewClient(&ClientConfig{
		Endpoint:       server.URL,
		BasicAuth:      true,
		Username:       "admin",
		Password:       "secret",
		RequestTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	_, err = client.ServiceRoot()
	if err == nil {
		t.Fatal("expected error after retries exhausted")
	}
	if !strings.Contains(err.Error(), "502") {
		t.Fatalf("expected 502 in error, got: %v", err)
	}
}

func TestLiveClientPreexistingSession(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/redfish/v1", func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Auth-Token")
		if token != "my-preexisting-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"Id": "RootService", "RedfishVersion": "1.0.0"})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client, err := NewClient(&ClientConfig{
		Endpoint:       server.URL,
		SessionID:      "preexisting-session-id",
		SessionToken:   "my-preexisting-token",
		RequestTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	root, err := client.ServiceRoot()
	if err != nil {
		t.Fatalf("ServiceRoot failed: %v", err)
	}
	if root.RedfishVersion != "1.0.0" {
		t.Fatalf("expected 1.0.0, got %s", root.RedfishVersion)
	}
}

func TestLiveClient429Retry(t *testing.T) {
	attempts := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/redfish/v1", func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"Id": "RootService", "RedfishVersion": "1.0.0"})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client, err := NewClient(&ClientConfig{
		Endpoint:       server.URL,
		BasicAuth:      true,
		Username:       "admin",
		Password:       "secret",
		RequestTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	_, err = client.ServiceRoot()
	if err != nil {
		t.Fatalf("expected success after 429 retry, got: %v", err)
	}
}

func TestIsRetryableStatus(t *testing.T) {
	cases := []struct {
		code  int
		retry bool
	}{
		{429, true},
		{502, true},
		{503, true},
		{504, true},
		{408, true},
		{401, false},
		{403, false},
		{404, false},
		{500, false},
		{200, false},
	}
	for _, tc := range cases {
		got := isRetryableStatus(tc.code)
		if got != tc.retry {
			t.Errorf("isRetryableStatus(%d) = %v, want %v", tc.code, got, tc.retry)
		}
	}
}
