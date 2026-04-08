package redfish

import (
	"fmt"
	"testing"
)

func TestCategorizeErrorHTTPStatus(t *testing.T) {
	tests := []struct {
		name     string
		err      string
		wantCat  string
		wantHTTP int
	}{
		{"401", "HTTP request failed: 401 Unauthorized", ErrCatAuth, 401},
		{"403", "HTTP 403 Forbidden", ErrCatPermission, 403},
		{"404", "resource not found: 404", ErrCatNotFound, 404},
		{"409", "conflict: 409 ETag mismatch", ErrCatConflict, 409},
		{"429", "rate limited: 429 Too Many Requests", ErrCatRateLimit, 429},
		{"400", "bad request: 400", ErrCatValidation, 400},
		{"500", "internal server error: 500", ErrCatRemote, 500},
		{"503", "service unavailable: 503", ErrCatRemote, 503},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ne := CategorizeError(fmt.Errorf("%s", tt.err))
			if ne.Category != tt.wantCat {
				t.Errorf("expected category %q, got %q", tt.wantCat, ne.Category)
			}
			if ne.HTTPStatus != tt.wantHTTP {
				t.Errorf("expected HTTP %d, got %d", tt.wantHTTP, ne.HTTPStatus)
			}
		})
	}
}

func TestCategorizeErrorTransport(t *testing.T) {
	tests := []string{
		"dial tcp 192.168.1.1:443: connection refused",
		"connection reset by peer",
		"broken pipe",
		"tls handshake timeout",
	}
	for _, msg := range tests {
		ne := CategorizeError(fmt.Errorf("%s", msg))
		if ne.Category != ErrCatTransport {
			t.Errorf("expected transport for %q, got %q", msg, ne.Category)
		}
	}
}

func TestCategorizeErrorTimeout(t *testing.T) {
	tests := []string{
		"context deadline exceeded",
		"request timeout",
		"context canceled",
	}
	for _, msg := range tests {
		ne := CategorizeError(fmt.Errorf("%s", msg))
		if ne.Category != ErrCatTimeout {
			t.Errorf("expected timeout for %q, got %q", msg, ne.Category)
		}
	}
}

func TestCategorizeErrorAuth(t *testing.T) {
	ne := CategorizeError(fmt.Errorf("session expired, please re-authenticate"))
	if ne.Category != ErrCatAuth {
		t.Errorf("expected auth, got %q", ne.Category)
	}
}

func TestCategorizeErrorUnknown(t *testing.T) {
	ne := CategorizeError(fmt.Errorf("something completely unexpected"))
	if ne.Category != ErrCatUnknown {
		t.Errorf("expected unknown, got %q", ne.Category)
	}
}

func TestCategorizeErrorNil(t *testing.T) {
	if CategorizeError(nil) != nil {
		t.Error("expected nil for nil error")
	}
}

func TestNormalizedErrorString(t *testing.T) {
	ne := &NormalizedError{Category: ErrCatAuth, Message: "bad creds", HTTPStatus: 401}
	want := "[auth] (HTTP 401) bad creds"
	if ne.Error() != want {
		t.Errorf("expected %q, got %q", want, ne.Error())
	}

	ne2 := &NormalizedError{Category: ErrCatTimeout, Message: "timed out"}
	want2 := "[timeout] timed out"
	if ne2.Error() != want2 {
		t.Errorf("expected %q, got %q", want2, ne2.Error())
	}
}

func TestExtendedInfoExtraction(t *testing.T) {
	msg := `HTTP 500: {"error":{"@Message.ExtendedInfo":[{"MessageId":"Base.1.0.InternalError","Message":"Internal error"}]}}`
	ne := CategorizeError(fmt.Errorf("%s", msg))
	if ne.Category != ErrCatRemote {
		t.Errorf("expected remote, got %q", ne.Category)
	}
	if len(ne.ExtendedInfo) != 1 {
		t.Fatalf("expected 1 extended info entry, got %d", len(ne.ExtendedInfo))
	}
	if ne.ExtendedInfo[0]["MessageId"] != "Base.1.0.InternalError" {
		t.Errorf("expected MessageId, got %v", ne.ExtendedInfo[0])
	}
}
