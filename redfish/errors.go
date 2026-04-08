package redfish

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Error category constants.
const (
	ErrCatAuth       = "auth"
	ErrCatPermission = "permission"
	ErrCatNotFound   = "not_found"
	ErrCatValidation = "validation"
	ErrCatConflict   = "conflict"
	ErrCatRateLimit  = "rate_limit"
	ErrCatTransport  = "transport"
	ErrCatTimeout    = "timeout"
	ErrCatRemote     = "remote"
	ErrCatUnknown    = "unknown"
)

// NormalizedError wraps a Redfish/HTTP error with a category and optional extended info.
type NormalizedError struct {
	Category     string                   `json:"category"`
	Message      string                   `json:"message"`
	HTTPStatus   int                      `json:"http_status,omitempty"`
	ExtendedInfo []map[string]interface{} `json:"extended_info,omitempty"`
}

func (e *NormalizedError) Error() string {
	if e.HTTPStatus > 0 {
		return fmt.Sprintf("[%s] (HTTP %d) %s", e.Category, e.HTTPStatus, e.Message)
	}
	return fmt.Sprintf("[%s] %s", e.Category, e.Message)
}

// CategorizeError inspects an error and returns a NormalizedError with appropriate category.
func CategorizeError(err error) *NormalizedError {
	if err == nil {
		return nil
	}

	msg := err.Error()
	lower := strings.ToLower(msg)

	// Check for HTTP status-based errors (gofish returns these in error messages)
	if status, ok := extractHTTPStatus(lower); ok {
		ne := &NormalizedError{
			Message:    msg,
			HTTPStatus: status,
		}
		ne.ExtendedInfo = extractExtendedInfo(msg)

		switch {
		case status == http.StatusUnauthorized:
			ne.Category = ErrCatAuth
		case status == http.StatusForbidden:
			ne.Category = ErrCatPermission
		case status == http.StatusNotFound:
			ne.Category = ErrCatNotFound
		case status == http.StatusConflict:
			ne.Category = ErrCatConflict
		case status == http.StatusPreconditionFailed, status == http.StatusBadRequest:
			ne.Category = ErrCatValidation
		case status == http.StatusTooManyRequests:
			ne.Category = ErrCatRateLimit
		case status >= 500:
			ne.Category = ErrCatRemote
		default:
			ne.Category = ErrCatUnknown
		}
		return ne
	}

	// Check for transport/connection errors
	if containsAny(lower, "connection refused", "connection reset", "broken pipe",
		"no such host", "network is unreachable", "dial tcp", "dial udp",
		"tls handshake", "certificate", "x509") {
		return &NormalizedError{Category: ErrCatTransport, Message: msg}
	}

	// Check for timeout errors
	if containsAny(lower, "timeout", "deadline exceeded", "context canceled") {
		return &NormalizedError{Category: ErrCatTimeout, Message: msg}
	}

	// Check for auth-related errors
	if containsAny(lower, "unauthorized", "authentication", "login failed", "session expired") {
		return &NormalizedError{Category: ErrCatAuth, Message: msg}
	}

	return &NormalizedError{Category: ErrCatUnknown, Message: msg}
}

// extractHTTPStatus attempts to find an HTTP status code in an error string.
func extractHTTPStatus(lower string) (int, bool) {
	statusPatterns := map[string]int{
		"401":                    http.StatusUnauthorized,
		"403":                    http.StatusForbidden,
		"404":                    http.StatusNotFound,
		"400":                    http.StatusBadRequest,
		"409":                    http.StatusConflict,
		"412":                    http.StatusPreconditionFailed,
		"429":                    http.StatusTooManyRequests,
		"500":                    http.StatusInternalServerError,
		"501":                    http.StatusNotImplemented,
		"502":                    http.StatusBadGateway,
		"503":                    http.StatusServiceUnavailable,
	}

	for pattern, status := range statusPatterns {
		if strings.Contains(lower, pattern) {
			return status, true
		}
	}
	return 0, false
}

// extractExtendedInfo attempts to parse @Message.ExtendedInfo from error messages.
func extractExtendedInfo(msg string) []map[string]interface{} {
	// Look for JSON object in error message that might contain extended info
	start := strings.Index(msg, "{")
	if start < 0 {
		return nil
	}

	jsonStr := msg[start:]
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		return nil
	}

	// Check for @Message.ExtendedInfo or error.@Message.ExtendedInfo
	if info, ok := extractInfoFromParsed(parsed); ok {
		return info
	}

	return nil
}

func extractInfoFromParsed(parsed map[string]interface{}) ([]map[string]interface{}, bool) {
	// Direct @Message.ExtendedInfo
	if info, ok := parsed["@Message.ExtendedInfo"]; ok {
		return toMapSlice(info)
	}

	// Nested in error object
	if errObj, ok := parsed["error"]; ok {
		if errMap, ok := errObj.(map[string]interface{}); ok {
			if info, ok := errMap["@Message.ExtendedInfo"]; ok {
				return toMapSlice(info)
			}
		}
	}

	return nil, false
}

func toMapSlice(v interface{}) ([]map[string]interface{}, bool) {
	arr, ok := v.([]interface{})
	if !ok {
		return nil, false
	}
	result := make([]map[string]interface{}, 0, len(arr))
	for _, item := range arr {
		if m, ok := item.(map[string]interface{}); ok {
			result = append(result, m)
		}
	}
	if len(result) == 0 {
		return nil, false
	}
	return result, true
}

func containsAny(s string, patterns ...string) bool {
	for _, p := range patterns {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}
