// Package wechatstore provides a concurrent, multi-shop WeChat Shop API client.
package wechatstore

import (
	"context"
	"net/http"
	"time"

	"github.com/whalesky-labs/wechatStore-sdk-golang/internal/api"
	"github.com/whalesky-labs/wechatStore-sdk-golang/types"
)

type (
	Option          = api.Option
	ID              = types.ID
	File            = types.File
	ValidationError = api.ValidationError
	TransportError  = api.TransportError
	HTTPError       = api.HTTPError
	APIError        = api.APIError
	DecodeError     = api.DecodeError
)

// Ptr distinguishes an explicit zero, false or empty string from an omitted field.
func Ptr[T any](v T) *T                    { return &v }
func WithHTTPClient(h *http.Client) Option { return api.WithHTTPClient(h) }
func WithTimeout(d time.Duration) Option   { return api.WithTimeout(d) }
func WithBaseURL(base string) Option       { return api.WithBaseURL(base) }

// Raw calls a catalog operation by its original name or PHP operation name.
// The result contains the full JSON object or the downloaded media bytes.
func (c *Client) Raw(ctx context.Context, name, accessToken string, params map[string]any) ([]byte, error) {
	return c.client.Raw(ctx, name, accessToken, params)
}
