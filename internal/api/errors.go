package api

import (
	"context"
	"errors"
	"fmt"
)

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "wechatstore: invalid " + e.Field }

type DecodeError struct{ Field string }

func (e *DecodeError) Error() string { return "wechatstore: invalid response " + e.Field }

type TransportError struct{ cause error }

func (e *TransportError) Error() string { return "wechatstore: transport failed" }
func (e *TransportError) Unwrap() error { return e.cause }

func transportError(ctx context.Context, err error) error {
	// net/http errors can contain the full request URL, including credentials.
	cause := ctx.Err()
	if cause == nil && errors.Is(err, context.DeadlineExceeded) {
		cause = context.DeadlineExceeded
	}
	if cause == nil && errors.Is(err, context.Canceled) {
		cause = context.Canceled
	}
	return &TransportError{cause}
}

type HTTPError struct{ StatusCode int }

func (e *HTTPError) Error() string { return fmt.Sprintf("wechatstore: HTTP status %d", e.StatusCode) }

// APIError keeps server details available without including them in logs by default.
type APIError struct {
	Code      int64
	Message   string
	RequestID string
	Response  []byte
}

func (e *APIError) Error() string { return fmt.Sprintf("wechatstore: API error %d", e.Code) }
