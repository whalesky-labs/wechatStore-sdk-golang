package wechatstore_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	store "github.com/whalesky-labs/wechatStore-sdk-golang"
	"github.com/whalesky-labs/wechatStore-sdk-golang/services/compassv2"
	"github.com/whalesky-labs/wechatStore-sdk-golang/services/miniandstorebasic"
	"github.com/whalesky-labs/wechatStore-sdk-golang/services/order"
	"github.com/whalesky-labs/wechatStore-sdk-golang/services/resource"
)

func readBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	var data map[string]any
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestMultiShop(t *testing.T) {
	c := fixture(func(r *http.Request) (*http.Response, error) {
		body := readBody(t, r)
		if body["order_id"] != r.URL.Query().Get("access_token") || len(body) != 1 {
			t.Error("wrong shop")
		}
		return reply(`{"order":{"order_id":12345678901234567890123,"order_detail":{"product_infos":[{"sku_id":"0001"}]}}}`), nil
	})
	for _, shop := range []string{"one", "two+&", "three"} {
		t.Run(shop, func(t *testing.T) {
			t.Parallel()
			result, err := c.Order.GetOrder(t.Context(), shop, &order.GetOrderParams{OrderID: shop})
			if err != nil || result.Order.OrderID != "12345678901234567890123" || result.Order.OrderDetail.ProductInfos[0].SKUID != "0001" {
				t.Fatal(err)
			}
		})
	}
}

func TestOrderList(t *testing.T) {
	c := fixture(func(r *http.Request) (*http.Response, error) {
		body := readBody(t, r)
		if _, ok := body["update_time_range"]; ok || body["status"] != float64(0) || body["page_size"] != nil || body["create_time_range"].(map[string]any)["end_time"] != float64(2) {
			t.Fatal(body)
		}
		return reply(`{"errcode":"0","order_id_list":["00042",987654321098765432109876],"has_more":true}`), nil
	})
	result, err := c.Order.GetOrderList(t.Context(), "shop", &order.GetOrderListParams{Status: store.Ptr(int64(0)), CreateTimeRange: &order.GetOrderListParamsCreateTimeRange{StartTime: 1, EndTime: 2}})
	if err != nil || !result.HasMore || result.OrderIDList[0] != "00042" || result.OrderIDList[1] != "987654321098765432109876" {
		t.Fatal(err)
	}
}

func TestCompassV2(t *testing.T) {
	var input compassv2.LiveInsightV2Params
	if err := json.Unmarshal([]byte(`{"cat_id":"1511623042521344001"}`), &input); err != nil {
		t.Fatal(err)
	}
	c := fixture(func(r *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(body), `"cat_id":[1511623042521344001]`) {
			t.Fatalf("invalid category path %s: %v", body, err)
		}
		return reply(`{"data_status":{"yesterday_ready":null}}`), nil
	})
	result, err := c.CompassV2.LiveInsightV2(t.Context(), "shop", &input)
	if err != nil || result.DataStatus == nil || result.DataStatus.YesterdayReady != nil {
		t.Fatal(result, err)
	}
	c = fixture(func(r *http.Request) (*http.Response, error) {
		return reply(`{"list":[{"categoryId":1,"sub":[{"categoryId":2,"sub":[{"categoryId":3}]}]}]}`), nil
	})
	tree, err := c.CompassV2.InsightCategoryV2(t.Context(), "shop", &compassv2.InsightCategoryV2Params{})
	if err != nil || tree.List[0].Sub[0].Sub[0].CategoryID != 3 {
		t.Fatal(tree, err)
	}
}

func TestAuthorization(t *testing.T) {
	c := fixture(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		switch r.URL.Path {
		case "/cgi-bin/token":
			if r.Method != "GET" || q.Get("appid") != "app" || q.Get("secret") != "secret" || q.Get("grant_type") != "client_credential" || r.Body != nil {
				t.Fatal("merchant token request")
			}
		case "/cgi-bin/stable_token":
			b := readBody(t, r)
			if len(q) != 0 || b["force_refresh"] != false || b["secret"] != "secret" {
				t.Fatal("stable token request")
			}
		case "/cgi-bin/component/api_component_token":
			b := readBody(t, r)
			if len(q) != 0 || b["component_verify_ticket"] != "ticket" || b["component_appsecret"] != "secret" {
				t.Fatal("ticket request")
			}
			return reply(`{"component_access_token":"component"}`), nil
		case "/cgi-bin/component/api_authorizer_token":
			b := readBody(t, r)
			if q.Get("component_access_token") != "component" || b["authorizer_appid"] != "shop" || b["authorizer_refresh_token"] != "refresh" || b["component_appid"] != "app" {
				t.Fatal("refresh request")
			}
			return reply(`{"authorizer_access_token":"shop-token","authorizer_refresh_token":"rotated"}`), nil
		default:
			t.Fatal(r.URL.Path)
		}
		return reply(`{"access_token":"merchant","expires_in":7200}`), nil
	})
	ctx := t.Context()
	merchant, err := c.Auth.GetAccessToken(ctx)
	if err != nil || merchant.AccessToken != "merchant" {
		t.Fatal(err)
	}
	stable, err := c.Auth.GetStableAccessToken(ctx, false)
	if err != nil || stable.ExpiresIn != 7200 {
		t.Fatal(err)
	}
	component, err := c.Auth.GetComponentAccessToken(ctx, "ticket")
	if err != nil {
		t.Fatal(err)
	}
	refresh, err := c.Auth.GetAuthorizerAccessToken(ctx, component.ComponentAccessToken, "shop", "refresh")
	if err != nil || refresh.AuthorizerRefreshToken != "rotated" {
		t.Fatal(err)
	}
	if _, err := c.Auth.GetAuthorizerList(ctx, "component", 0, 501); err == nil {
		t.Fatal("invalid count")
	}
	redirect := "https://example.org/return?a=1&b=2"
	u, err := url.Parse(c.Auth.BuildAuthorizationURL("pre", redirect, 0, "biz"))
	if err != nil || u.Query().Get("redirect_uri") != redirect || u.Query().Get("auth_type") != "3" || u.Query().Get("biz_appid") != "biz" {
		t.Fatal("invalid authorization URL")
	}
}

func TestMedia(t *testing.T) {
	c := fixture(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		switch r.URL.Path {
		case "/shop/ec/basics/video/uploadpart":
			if q.Get("video_upload_key") != "a+&b" || q.Get("partnum") != "1" {
				t.Fatal("fragment query")
			}
			file, header, err := r.FormFile("media")
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			data, err := io.ReadAll(file)
			if err != nil || string(data) != "content" || header.Filename != "chunk" {
				t.Fatal("fragment data")
			}
			return reply(`{"data":{"part_sha":"sum"}}`), nil
		case "/channels/ec/open/upload":
			if q.Get("upload_type") != "1" || q.Has("openid") || readBody(t, r)["openid"] != "buyer" {
				t.Fatal("URL mode")
			}
		case "/shop/ec/basics/img/uploadv2":
			if q.Get("scene_type") != "0" || q.Get("upload_type") != "1" || readBody(t, r)["img_url"] != "image" {
				t.Fatal("image URL")
			}
		case "/channels/ec/basics/media/get":
			if q.Get("media_id") != "id" {
				t.Fatal("media query")
			}
			return reply("\x00\x01\xff"), nil
		default:
			t.Fatal(r.URL.Path)
		}
		return reply("{}"), nil
	})
	ctx := t.Context()
	part, err := c.Resource.VideoUploadPart(ctx, "shop", &resource.VideoUploadPartParams{VideoUploadKey: "a+&b", PartNum: 1, Media: &store.File{Name: "chunk", Reader: strings.NewReader("content")}})
	if err != nil || part.Data.PartSHA != "sum" {
		t.Fatal(err)
	}
	if _, err := c.MiniAndStoreBasic.UploadEC(ctx, "shop", &miniandstorebasic.UploadECParams{UploadType: 1, OpenID: "buyer", FileURL: store.Ptr("file")}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Resource.ImgUploadV2(ctx, "shop", &resource.ImgUploadV2Params{UploadType: 1, ImgURL: store.Ptr("image")}); err != nil {
		t.Fatal(err)
	}
	data, err := c.Resource.GetDataByMediaID(ctx, "shop", &resource.GetDataByMediaIDParams{MediaID: "id"})
	if err != nil || string(data.Media) != "\x00\x01\xff" {
		t.Fatal(err)
	}
}

func TestErrors(t *testing.T) {
	ctx := t.Context()
	c := fixture(func(r *http.Request) (*http.Response, error) {
		return reply(`{"errcode":"40001","errmsg":"sensitive","rid":"request"}`), nil
	})
	_, err := c.Raw(ctx, "getorder", "shop", nil)
	var rejection *store.APIError
	if !errors.As(err, &rejection) || rejection.Code != 40001 || rejection.RequestID != "request" || rejection.Message != "sensitive" || strings.Contains(err.Error(), "sensitive") {
		t.Fatal(err)
	}
	var invalid *store.ValidationError
	if _, err = c.Raw(ctx, "getorder", "", nil); !errors.As(err, &invalid) {
		t.Fatal(err)
	}
	if _, err = c.Order.GetOrder(ctx, "shop", nil); !errors.As(err, &invalid) {
		t.Fatal(err)
	}
	c = fixture(func(*http.Request) (*http.Response, error) { return reply("invalid"), nil })
	var malformed *store.DecodeError
	if _, err = c.Raw(ctx, "getorder", "shop", nil); !errors.As(err, &malformed) {
		t.Fatal(err)
	}
	c = fixture(func(*http.Request) (*http.Response, error) { r := reply("bad"); r.StatusCode = 502; return r, nil })
	var httpErr *store.HTTPError
	if _, err = c.Raw(ctx, "getorder", "shop", nil); !errors.As(err, &httpErr) || httpErr.StatusCode != 502 {
		t.Fatal(err)
	}
	c = fixture(func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded })
	if _, err = c.Raw(ctx, "getorder", "private", nil); !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "private") {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = c.Raw(canceled, "getorder", "shop", nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = store.NewClient("", "", store.WithTimeout(-time.Second)).Raw(ctx, "getorder", "shop", nil); !errors.As(err, &invalid) {
		t.Fatal(err)
	}
}
