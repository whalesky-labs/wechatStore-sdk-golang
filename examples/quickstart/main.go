// Run with go run ./examples/quickstart. Both responses come from a local server.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	store "github.com/whalesky-labs/wechatStore-sdk-golang"
	"github.com/whalesky-labs/wechatStore-sdk-golang/services/order"
)

func main() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/stable_token":
			io.WriteString(w, `{"access_token":"example-token","expires_in":7200}`)
		case "/channels/ec/order/list/get":
			io.WriteString(w, `{"errcode":0,"order_id_list":[987654321098765432109876,"00042"],"has_more":false}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx := context.Background()
	client := store.NewClient("example-app", "example-secret", store.WithBaseURL(server.URL))
	token, err := client.Auth.GetStableAccessToken(ctx, false)
	if err != nil {
		log.Fatal(err)
	}
	params := &order.GetOrderListParams{
		CreateTimeRange: &order.GetOrderListParamsCreateTimeRange{StartTime: 1700000000, EndTime: 1700003600},
		PageSize:        store.Ptr(int64(20)),
	}
	result, err := client.Order.GetOrderList(ctx, token.AccessToken, params)
	if err != nil {
		log.Fatal(err)
	}
	for _, id := range result.OrderIDList {
		fmt.Println(id)
	}
}
