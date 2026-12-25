// Package auth implements merchant and third-party platform authorization.
package auth

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"github.com/whalesky-labs/wechatStore-sdk-golang/internal/api"
	"github.com/whalesky-labs/wechatStore-sdk-golang/services/common"
)

type Service struct {
	client        *api.Client
	appID, secret string
}

func New(client *api.Client, appID, secret string) *Service {
	return &Service{client: client, appID: appID, secret: secret}
}

func (s *Service) credentials() error {
	if strings.TrimSpace(s.appID) == "" || strings.TrimSpace(s.secret) == "" {
		return &api.ValidationError{Field: "application credentials"}
	}
	return nil
}

func (s *Service) GetAccessToken(ctx context.Context) (*common.GetAccessTokenResult, error) {
	if err := s.credentials(); err != nil {
		return nil, err
	}
	return common.New(s.client).GetAccessToken(ctx, &common.GetAccessTokenParams{AppID: s.appID, Secret: s.secret, GrantType: "client_credential"})
}

func (s *Service) GetStableAccessToken(ctx context.Context, forceRefresh bool) (*common.GetStableAccessTokenResult, error) {
	if err := s.credentials(); err != nil {
		return nil, err
	}
	return common.New(s.client).GetStableAccessToken(ctx, &common.GetStableAccessTokenParams{AppID: s.appID, Secret: s.secret, GrantType: "client_credential", ForceRefresh: &forceRefresh})
}

type ComponentToken struct {
	ComponentAccessToken string `json:"component_access_token"`
	ExpiresIn            int64  `json:"expires_in"`
}

type PreAuthorizationCode struct {
	PreAuthCode string `json:"pre_auth_code"`
	ExpiresIn   int64  `json:"expires_in"`
}

type AuthorizerToken struct {
	AuthorizerAccessToken  string `json:"authorizer_access_token"`
	AuthorizerRefreshToken string `json:"authorizer_refresh_token"`
	ExpiresIn              int64  `json:"expires_in"`
}

type AuthorizationInfo struct {
	AuthorizerToken
	AuthorizerAppID string            `json:"authorizer_appid"`
	FuncInfo        []json.RawMessage `json:"func_info"`
}

type Authorization struct {
	AuthorizationInfo AuthorizationInfo `json:"authorization_info"`
	AuthorizerInfo    json.RawMessage   `json:"authorizer_info"`
}

type AuthorizerList struct {
	TotalCount int64        `json:"total_count"`
	List       []Authorizer `json:"list"`
}

type Authorizer struct {
	AuthorizerAppID string `json:"authorizer_appid"`
	RefreshToken    string `json:"refresh_token"`
	AuthTime        int64  `json:"auth_time"`
}

func (s *Service) GetComponentAccessToken(ctx context.Context, ticket string) (*ComponentToken, error) {
	if err := s.credentials(); err != nil {
		return nil, err
	}
	return component[ComponentToken](ctx, s, "api_component_token", "", map[string]any{
		"component_appsecret": s.secret, "component_verify_ticket": ticket,
	})
}

func (s *Service) CreatePreAuthorizationCode(ctx context.Context, token string) (*PreAuthorizationCode, error) {
	return component[PreAuthorizationCode](ctx, s, "api_create_preauthcode", token, map[string]any{})
}

// BuildAuthorizationURL uses auth_type=3 when authType is zero.
func (s *Service) BuildAuthorizationURL(preAuthCode, redirectURI string, authType int, businessAppID string) string {
	if authType == 0 {
		authType = 3
	}
	q := url.Values{"component_appid": {s.appID}, "pre_auth_code": {preAuthCode}, "redirect_uri": {redirectURI}, "auth_type": {strconv.Itoa(authType)}}
	if businessAppID != "" {
		q.Set("biz_appid", businessAppID)
	}
	return "https://mp.weixin.qq.com/cgi-bin/componentloginpage?" + q.Encode()
}

func (s *Service) QueryAuthorization(ctx context.Context, token, code string) (*Authorization, error) {
	return component[Authorization](ctx, s, "api_query_auth", token, map[string]any{"authorization_code": code})
}

func (s *Service) GetAuthorizerAccessToken(ctx context.Context, token, authorizerAppID, refreshToken string) (*AuthorizerToken, error) {
	return component[AuthorizerToken](ctx, s, "api_authorizer_token", token, map[string]any{
		"authorizer_appid": authorizerAppID, "authorizer_refresh_token": refreshToken,
	})
}

func (s *Service) GetAuthorizerInfo(ctx context.Context, token, authorizerAppID string) (*Authorization, error) {
	return component[Authorization](ctx, s, "api_get_authorizer_info", token, map[string]any{"authorizer_appid": authorizerAppID})
}

func (s *Service) GetAuthorizerList(ctx context.Context, token string, offset, count int) (*AuthorizerList, error) {
	if offset < 0 || count < 1 || count > 500 {
		return nil, &api.ValidationError{Field: "offset or count"}
	}
	return component[AuthorizerList](ctx, s, "api_get_authorizer_list", token, map[string]any{"offset": offset, "count": count})
}

func component[T any](ctx context.Context, s *Service, method, token string, body map[string]any) (*T, error) {
	body["component_appid"] = s.appID
	for k, v := range body {
		if str, ok := v.(string); ok && strings.TrimSpace(str) == "" {
			return nil, &api.ValidationError{Field: k}
		}
	}
	return api.Component[T](ctx, s.client, method, token, body)
}
