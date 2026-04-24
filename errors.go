package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type HTTPStatusError struct {
	op     string
	status int
	body   []byte
}

func (e *HTTPStatusError) Error() string {
	switch e.status {
	case http.StatusBadRequest:
		return fmt.Sprintf("%s failed: bad request (%s)", e.op, summarizeBody(e.body))
	case http.StatusUnauthorized:
		return fmt.Sprintf("%s failed: unauthorized", e.op)
	case http.StatusForbidden:
		xmlCode := extractXMLCode(e.body)
		if xmlCode != "" {
			return fmt.Sprintf("%s failed: forbidden (%s)", e.op, xmlCode)
		}
		return fmt.Sprintf("%s failed: forbidden", e.op)
	case http.StatusNotFound:
		return fmt.Sprintf("%s failed: not found", e.op)
	case http.StatusTooManyRequests:
		return fmt.Sprintf("%s failed: rate limited", e.op)
	default:
		if e.status >= 500 {
			return fmt.Sprintf("%s failed: server error (%d)", e.op, e.status)
		}
		return fmt.Sprintf("%s failed: HTTP %d (%s)", e.op, e.status, summarizeBody(e.body))
	}
}

func summarizeBody(body []byte) string {
	msg := strings.TrimSpace(string(body))
	if msg == "" {
		return "empty response body"
	}
	if len(msg) > 160 {
		return msg[:160] + "..."
	}
	return msg
}

func extractXMLCode(body []byte) string {
	msg := string(body)
	start := strings.Index(msg, "<Code>")
	end := strings.Index(msg, "</Code>")
	if start == -1 || end == -1 || end <= start+6 {
		return ""
	}
	return msg[start+6 : end]
}

func apiError(op string, status int, body []byte) error {
	return &HTTPStatusError{op: op, status: status, body: body}
}

func shouldRetry(err error) bool {
	var statusErr *HTTPStatusError
	if errors.As(err, &statusErr) {
		if statusErr.status == http.StatusTooManyRequests {
			return true
		}
		return statusErr.status >= 500
	}

	var netErr interface{ Timeout() bool }
	if errors.As(err, &netErr) {
		return true
	}

	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection reset") || strings.Contains(msg, "temporary")
}
