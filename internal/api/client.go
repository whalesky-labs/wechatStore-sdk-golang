// Package api implements the shared WeChat Shop HTTP transport.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/whalesky-labs/wechatStore-sdk-golang/types"
)

type Client struct {
	http    http.Client
	base    string
	timeout time.Duration
	invalid string
}
type Option func(*Client)

func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h == nil {
			c.invalid = "HTTP client"
			return
		}
		c.http.Transport = h.Transport
		c.http.Jar = h.Jar
		c.http.Timeout = h.Timeout
	}
}
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		if timeout <= 0 {
			c.invalid = "timeout"
			return
		}
		c.timeout = timeout
	}
}
func WithBaseURL(base string) Option {
	return func(c *Client) {
		u, err := url.Parse(base)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			c.invalid = "base URL"
			return
		}
		c.base = strings.TrimRight(base, "/")
	}
}
func New(opts ...Option) *Client {
	c := &Client{base: "https://api.weixin.qq.com"}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	if c.timeout > 0 {
		c.http.Timeout = c.timeout
	}
	if c.http.Timeout <= 0 {
		c.http.Timeout = 30 * time.Second
	}
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return c
}

// Call uses a generated operation and decodes its successful response.
func Call[T, P any](ctx context.Context, c *Client, name, token string, params *P, file *types.File) (*T, error) {
	if params == nil {
		return nil, &ValidationError{Field: "params"}
	}
	op := operations[name]
	data, err := c.request(ctx, op, token, params, file)
	if err != nil {
		return nil, err
	}
	return decode[T](data)
}

func Download[P any](ctx context.Context, c *Client, name, token string, params *P) ([]byte, error) {
	if params == nil {
		return nil, &ValidationError{Field: "params"}
	}
	return c.request(ctx, operations[name], token, params, nil)
}

// Component sends a service-provider request using the same transport and errors.
func Component[T any](ctx context.Context, c *Client, method, token string, body any) (*T, error) {
	op := operation{method: "POST", path: "/cgi-bin/component/" + method}
	if method != "api_component_token" {
		op.token = "component_access_token"
	}
	data, err := c.request(ctx, op, token, body, nil)
	if err != nil {
		return nil, err
	}
	return decode[T](data)
}

func (c *Client) Raw(ctx context.Context, name, token string, params map[string]any) ([]byte, error) {
	op, ok := operations[aliases[name]]
	if !ok {
		return nil, &ValidationError{Field: "API name"}
	}
	fields := make(map[string]any, len(params))
	var file *types.File
	for k, v := range params {
		if k == "access_token" || k == "component_access_token" {
			return nil, &ValidationError{Field: k}
		}
		if op.file != "" && k == op.file {
			file, ok = v.(*types.File)
			if !ok {
				return nil, &ValidationError{Field: k}
			}
			continue
		}
		fields[k] = v
	}
	return c.request(ctx, op, token, fields, file)
}

func (c *Client) request(ctx context.Context, op operation, token string, params any, file *types.File) ([]byte, error) {
	if c == nil || ctx == nil {
		return nil, &ValidationError{Field: "client or context"}
	}
	if c.invalid != "" {
		return nil, &ValidationError{Field: c.invalid}
	}
	if ctx.Err() != nil {
		return nil, transportError(ctx, ctx.Err())
	}
	if op.token != "" && strings.TrimSpace(token) == "" {
		return nil, &ValidationError{Field: op.token}
	}
	query, body, contentType, err := op.encode(params, file)
	if err != nil {
		return nil, err
	}
	if op.token != "" {
		query.Set(op.token, token)
	}
	req, err := http.NewRequestWithContext(ctx, op.method, c.base+op.path, body)
	if err != nil {
		return nil, &ValidationError{Field: "request"}
	}
	req.URL.RawQuery = query.Encode()
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, transportError(ctx, err)
	}
	defer resp.Body.Close()
	const limit = 32 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, transportError(ctx, err)
	}
	if len(raw) > limit {
		return nil, &DecodeError{Field: "body exceeds 32 MiB"}
	}
	if err := checkResponse(resp.StatusCode, raw, op.binary); err != nil {
		return nil, err
	}
	return raw, nil
}

func checkResponse(status int, data []byte, binary bool) error {
	var envelope struct {
		Code    json.Number     `json:"errcode"`
		Message json.RawMessage `json:"errmsg"`
		RID     string          `json:"rid"`
	}
	trimmed := bytes.TrimSpace(data)
	object := len(trimmed) > 0 && trimmed[0] == '{'
	valid := object && json.Unmarshal(data, &envelope) == nil
	if valid && envelope.Code != "" {
		code, err := envelope.Code.Int64()
		if err != nil {
			return &DecodeError{Field: "errcode"}
		}
		if code != 0 {
			var message string
			if json.Unmarshal(envelope.Message, &message) != nil {
				message = string(envelope.Message)
			}
			return &APIError{Code: code, Message: message, RequestID: envelope.RID, Response: data}
		}
	}
	if status < 200 || status >= 300 {
		return &HTTPError{StatusCode: status}
	}
	if !valid && (!binary || object || len(data) == 0) {
		return &DecodeError{Field: "body"}
	}
	return nil
}

func decode[T any](data []byte) (*T, error) {
	var result T
	if json.Unmarshal(data, &result) != nil {
		return nil, &DecodeError{Field: "fields"}
	}
	return &result, nil
}
