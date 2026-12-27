package teleonomy

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Error is a request that the API refused, that failed or that timed out. Find
// it with [errors.As].
type Error struct {
	// Status is the HTTP status. It is zero when no complete response arrived
	// or its JSON could not be decoded.
	Status int

	// Code is the API's error code, such as "not_found". When the response has
	// none it is a default for the status. The client's own codes are
	// "network_error", "timeout" and "invalid_response".
	Code string

	// Message describes the error to a person. It never repeats a body that is
	// not an API error, such as a proxy's page.
	Message string

	// Metadata has what a caller needs to act on some codes, such as the "run"
	// to wait for with RUN_NOT_FINISHED. It is empty for most codes.
	Metadata map[string]string

	cause error
}

// Error returns the code, the status when there is one, the message and the
// cause.
func (e *Error) Error() string {
	var text strings.Builder
	text.WriteString("teleonomy: " + e.Code)
	if e.Status != 0 {
		fmt.Fprintf(&text, " (HTTP %d)", e.Status)
	}
	text.WriteString(": " + e.Message)
	if e.cause != nil {
		text.WriteString(" " + e.cause.Error())
	}
	return text.String()
}

// Unwrap returns the transport or decoding error behind e, or nil.
func (e *Error) Unwrap() error { return e.cause }

type errorDefault struct{ code, message string }

var (
	timeout     = errorDefault{"timeout", "The request timed out."}
	unavailable = errorDefault{"service_unavailable", "The service is temporarily unavailable."}
)

func defaultError(status int) errorDefault {
	switch status {
	case 400:
		return errorDefault{"invalid_argument", "The request was invalid."}
	case 401:
		return errorDefault{"unauthenticated", "Sign in to continue."}
	case 403:
		return errorDefault{"permission_denied", "You do not have permission to do this."}
	case 404:
		return errorDefault{"not_found", "The requested resource was not found."}
	case 409:
		return errorDefault{"conflict", "The request conflicts with the current resource state."}
	case 429:
		return errorDefault{"rate_limited", "Too many requests. Try again later."}
	case 500:
		return errorDefault{"internal", "The service encountered an internal error."}
	case 502, 503:
		return unavailable
	case 408, 504:
		return timeout
	}
	return errorDefault{"unknown", fmt.Sprintf("Request failed (HTTP %d).", status)}
}

// httpError reads {"error": {"code", "message", "metadata"}}. A proxy can send
// text or HTML instead, which the defaults replace.
func httpError(status int, body []byte) error {
	fallback := defaultError(status)
	result := &Error{Status: status, Code: fallback.code, Message: fallback.message}
	// The fields are decoded apart so that one of a wrong type leaves the others.
	var envelope struct {
		Error struct{ Code, Message, Metadata any }
	}
	if json.Unmarshal(body, &envelope) != nil {
		return result
	}
	if code, ok := envelope.Error.Code.(string); ok && strings.TrimSpace(code) != "" {
		result.Code = code
	}
	if message, ok := envelope.Error.Message.(string); ok && strings.TrimSpace(message) != "" {
		result.Message = message
	}
	metadata, _ := envelope.Error.Metadata.(map[string]any)
	for key, value := range metadata {
		if text, ok := value.(string); ok {
			if result.Metadata == nil {
				result.Metadata = map[string]string{}
			}
			result.Metadata[key] = text
		}
	}
	return result
}

func invalidResponse(status int, cause error) error {
	return &Error{Status: status, Code: "invalid_response", Message: "The service returned an invalid response.", cause: cause}
}
