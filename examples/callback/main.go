// Run with go run ./examples/callback to simulate an encrypted payment event.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strconv"

	"github.com/whalesky-labs/wechatStore-sdk-golang/callback"
)

func main() {
	key := base64.RawStdEncoding.EncodeToString(make([]byte, 32))
	crypto, err := callback.NewCrypto("example-token", key, "example-app")
	if err != nil {
		log.Fatal(err)
	}
	// In a handler, use r.URL.Query() and the actual request body.
	envelope, err := crypto.EncryptReply("123", json.RawMessage(`{"Event":"channels_ec_order_pay","order_info":{"order_id":"00042"}}`))
	if err != nil {
		log.Fatal(err)
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		log.Fatal(err)
	}
	query := url.Values{"nonce": {envelope.Nonce}, "timestamp": {strconv.FormatInt(envelope.TimeStamp, 10)}, "msg_signature": {envelope.MsgSignature}}
	message, err := crypto.Open(query, body)
	if err != nil {
		log.Fatal(err)
	}
	if event, ok := message.Event.(*callback.OrderPay); ok && event.OrderInfo != nil {
		fmt.Println(message.Name, event.OrderInfo.OrderID)
	}
}
