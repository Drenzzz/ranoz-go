package main

import (
	"fmt"
	"net/http"
	"testing"
)

func TestShouldRetry_ServerError(t *testing.T) {
	tests := []int{500, 502, 503, 504}
	for _, status := range tests {
		err := apiError("test", status, []byte("error"))
		if !shouldRetry(err) {
			t.Errorf("expected shouldRetry=true for status %d", status)
		}
	}
}

func TestShouldRetry_TooManyRequests(t *testing.T) {
	err := apiError("test", http.StatusTooManyRequests, []byte("rate limited"))
	if !shouldRetry(err) {
		t.Error("expected shouldRetry=true for 429")
	}
}

func TestShouldRetry_ClientErrors(t *testing.T) {
	tests := []int{400, 401, 403, 404}
	for _, status := range tests {
		err := apiError("test", status, []byte("error"))
		if shouldRetry(err) {
			t.Errorf("expected shouldRetry=false for status %d", status)
		}
	}
}

func TestShouldRetry_NetworkError(t *testing.T) {
	err := fmt.Errorf("connection reset by peer")
	if !shouldRetry(err) {
		t.Error("expected shouldRetry=true for connection reset")
	}
}

func TestShouldRetry_TemporaryError(t *testing.T) {
	err := fmt.Errorf("temporary failure in name resolution")
	if !shouldRetry(err) {
		t.Error("expected shouldRetry=true for temporary error")
	}
}

func TestShouldRetry_RegularError(t *testing.T) {
	err := fmt.Errorf("file not found")
	if shouldRetry(err) {
		t.Error("expected shouldRetry=false for regular error")
	}
}

func TestShouldRetry_TimeoutError(t *testing.T) {
	err := &mockTimeoutError{}
	if !shouldRetry(err) {
		t.Error("expected shouldRetry=true for timeout error")
	}
}

type mockTimeoutError struct{}

func (e *mockTimeoutError) Error() string   { return "timeout" }
func (e *mockTimeoutError) Timeout() bool   { return true }
func (e *mockTimeoutError) Temporary() bool { return true }

func TestSummarizeBody_Empty(t *testing.T) {
	got := summarizeBody([]byte(""))
	if got != "empty response body" {
		t.Errorf("expected 'empty response body', got %q", got)
	}
}

func TestSummarizeBody_Normal(t *testing.T) {
	got := summarizeBody([]byte("bad request"))
	if got != "bad request" {
		t.Errorf("expected 'bad request', got %q", got)
	}
}

func TestSummarizeBody_Truncated(t *testing.T) {
	long := make([]byte, 200)
	for i := range long {
		long[i] = 'a'
	}
	got := summarizeBody(long)
	if len(got) > 165 {
		t.Errorf("expected truncated body, got length %d", len(got))
	}
	if got[len(got)-3:] != "..." {
		t.Error("expected truncated body to end with ...")
	}
}

func TestExtractXMLCode_Present(t *testing.T) {
	body := []byte("<Error><Code>AccessDenied</Code><Message>Access Denied</Message></Error>")
	got := extractXMLCode(body)
	if got != "AccessDenied" {
		t.Errorf("expected 'AccessDenied', got %q", got)
	}
}

func TestExtractXMLCode_Missing(t *testing.T) {
	body := []byte("<Error><Message>No code here</Message></Error>")
	got := extractXMLCode(body)
	if got != "" {
		t.Errorf("expected empty string, got %q", got)
	}
}

func TestExtractXMLCode_EmptyBody(t *testing.T) {
	got := extractXMLCode([]byte(""))
	if got != "" {
		t.Errorf("expected empty string, got %q", got)
	}
}

func TestHTTPStatusError_Messages(t *testing.T) {
	tests := []struct {
		status int
		want   string
	}{
		{400, "test failed: bad request (error body)"},
		{401, "test failed: unauthorized"},
		{403, "test failed: forbidden"},
		{404, "test failed: not found"},
		{429, "test failed: rate limited"},
		{500, "test failed: server error (500)"},
		{503, "test failed: server error (503)"},
	}
	for _, tt := range tests {
		err := &HTTPStatusError{op: "test", status: tt.status, body: []byte("error body")}
		got := err.Error()
		if got != tt.want {
			t.Errorf("status %d: got %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestHTTPStatusError_ForbiddenWithXMLCode(t *testing.T) {
	body := []byte("<Error><Code>InvalidAccessKeyId</Code></Error>")
	err := &HTTPStatusError{op: "test", status: 403, body: body}
	got := err.Error()
	want := "test failed: forbidden (InvalidAccessKeyId)"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHTTPStatusError_UnsupportedStatus(t *testing.T) {
	err := &HTTPStatusError{op: "test", status: 418, body: []byte("I'm a teapot")}
	got := err.Error()
	want := "test failed: HTTP 418 (I'm a teapot)"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
