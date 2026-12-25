package callback

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"testing"
)

func TestVerifiedMessages(t *testing.T) {
	key := base64.RawStdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	c, err := NewCrypto("token", key, "app")
	if err != nil {
		t.Fatal(err)
	}
	check := url.Values{"timestamp": {"123"}, "nonce": {"456"}, "echostr": {"001"}}
	sig := sha1.Sum([]byte("123456token"))
	check.Set("signature", hex.EncodeToString(sig[:]))
	if echo, err := c.VerifyURL(check); err != nil || echo != "001" {
		t.Fatal(echo, err)
	}
	payload := json.RawMessage(`{"Event":"channels_ec_order_pay","order_info":{"order_id":9876543210987654321,"pay_time":1}}`)
	reply, err := c.EncryptReply("456", payload)
	if err != nil {
		t.Fatal(err)
	}
	check.Set("timestamp", strconv.FormatInt(reply.TimeStamp, 10))
	check.Set("msg_signature", reply.MsgSignature)
	body, _ := json.Marshal(reply)
	msg, err := c.Open(check, body)
	if err != nil || msg.Event.(*OrderPay).OrderInfo.OrderID != "9876543210987654321" || !bytes.Equal(msg.Raw, payload) {
		t.Fatal(err)
	}
	other, err := NewCrypto("token", key, "other")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Open(check, body); !errors.Is(err, ErrMessage) {
		t.Fatal(err)
	}
	check.Del("msg_signature")
	check.Set("signature", signature("token", check.Get("timestamp"), "456"))
	if _, err := c.Open(check, body); !errors.Is(err, ErrSignature) {
		t.Fatal("URL signature accepted for encrypted message")
	}
	for _, bad := range []string{"invalid", base64.StdEncoding.EncodeToString(make([]byte, 16)), base64.StdEncoding.EncodeToString(make([]byte, 32))} {
		if _, err := c.decrypt(bad); !errors.Is(err, ErrMessage) {
			t.Fatal(err)
		}
	}
}

func TestParseAndDispatch(t *testing.T) {
	msg, err := Parse([]byte(`<xml><Event><![CDATA[channels_ec_order_pay]]></Event><order_info><order_id>0004</order_id></order_info></xml>`))
	if err != nil || msg.Event.(*OrderPay).OrderInfo.OrderID != "0004" {
		t.Fatal(err)
	}
	var d Dispatcher
	var calls string
	d.On(msg.Name, func(context.Context, *Message) error { calls += "first"; return nil })
	d.On("*", func(context.Context, *Message) error { calls += "second"; return nil })
	if err := d.Dispatch(t.Context(), msg); err != nil || calls != "firstsecond" {
		t.Fatal(calls, err)
	}
	raw := []byte(`{"InfoType":"component_verify_ticket","ComponentVerifyTicket":"ticket"}`)
	msg, err = Parse(raw)
	if err != nil || msg.Name != "component_verify_ticket" || msg.Event != nil || !bytes.Equal(msg.Raw, raw) {
		t.Fatal(err)
	}
	msg, err = Parse([]byte(`{"event":"commkf_send_msg_to_kf","MsgType":"event","msg_type":"text","text":{"content":"hello"}}`))
	if err != nil || msg.Event.(*CommKFSendMsgToKF).Text.Content != "hello" {
		t.Fatal(err)
	}
}
