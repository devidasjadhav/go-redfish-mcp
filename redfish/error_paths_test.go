package redfish

import (
	"fmt"
	"sync"
	"testing"
)

func TestErrorCategoryMappings(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{fmt.Errorf("HTTP 401 Unauthorized"), ErrCatAuth},
		{fmt.Errorf("HTTP 404 Not Found"), ErrCatNotFound},
		{fmt.Errorf("HTTP 429 Too Many Requests"), ErrCatRateLimit},
		{fmt.Errorf("dial tcp: connection refused"), ErrCatTransport},
		{fmt.Errorf("context deadline exceeded"), ErrCatTimeout},
	}
	for _, tc := range cases {
		got := CategorizeError(tc.err)
		if got.Category != tc.want {
			t.Fatalf("expected %s, got %s", tc.want, got.Category)
		}
	}
}

func TestExtendedInfoIsPreserved(t *testing.T) {
	err := fmt.Errorf(`HTTP 500 {"error":{"@Message.ExtendedInfo":[{"MessageId":"Base.1.0.GeneralError","Message":"boom"}]}}`)
	ne := CategorizeError(err)
	if len(ne.ExtendedInfo) != 1 {
		t.Fatalf("expected extended info preserved, got %#v", ne.ExtendedInfo)
	}
}

func TestConcurrentMockCallsThreadSafety(t *testing.T) {
	client := NewMockClient()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = client.Systems()
			_, _ = client.Managers()
			_, _ = client.Chassis()
			_, _ = client.GetSystem("System.1")
		}()
	}
	wg.Wait()

	status := client.Status()
	if status.TotalOps == 0 {
		t.Fatal("expected operations to be tracked")
	}
}
