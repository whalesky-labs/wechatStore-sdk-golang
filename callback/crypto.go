package callback

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ErrSignature = errors.New("wechatstore: invalid callback signature")

type Crypto struct {
	token string
	appID []byte
	block cipher.Block
	iv    []byte
}

func NewCrypto(token, encodingAESKey, appID string) (*Crypto, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSuffix(encodingAESKey, "=") + "=")
	if err != nil || len(key) != 32 || token == "" || appID == "" {
		return nil, errors.New("wechatstore: invalid callback configuration")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return &Crypto{token: token, appID: []byte(appID), block: block, iv: key[:aes.BlockSize]}, nil
}

func signature(parts ...string) string {
	sort.Strings(parts)
	digest := sha1.Sum([]byte(strings.Join(parts, "")))
	return hex.EncodeToString(digest[:])
}

// VerifyURL authenticates the initial URL check and returns the exact echo string.
func (c *Crypto) VerifyURL(query url.Values) (string, error) {
	ts, nonce, echo := query.Get("timestamp"), query.Get("nonce"), query.Get("echostr")
	expected := signature(c.token, ts, nonce)
	if ts == "" || nonce == "" || echo == "" || subtle.ConstantTimeCompare([]byte(query.Get("signature")), []byte(expected)) != 1 {
		return "", ErrSignature
	}
	return echo, nil
}

// Open requires msg_signature over the ciphertext before decryption.
func (c *Crypto) Open(query url.Values, body []byte) (*Message, error) {
	var envelope struct{ Encrypt string }
	if unmarshal(body, &envelope) != nil || envelope.Encrypt == "" {
		return nil, ErrMessage
	}
	ts, nonce := query.Get("timestamp"), query.Get("nonce")
	expected := signature(c.token, ts, nonce, envelope.Encrypt)
	if ts == "" || nonce == "" || subtle.ConstantTimeCompare([]byte(query.Get("msg_signature")), []byte(expected)) != 1 {
		return nil, ErrSignature
	}
	plain, err := c.decrypt(envelope.Encrypt)
	if err != nil {
		return nil, err
	}
	return Parse(plain)
}

// WeChat pads to 32 bytes and prefixes the message with 16 random bytes and a uint32 length.
func (c *Crypto) decrypt(encoded string) ([]byte, error) {
	buf, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(buf) == 0 || len(buf)%32 != 0 {
		return nil, ErrMessage
	}
	cipher.NewCBCDecrypter(c.block, c.iv).CryptBlocks(buf, buf)
	pad := int(buf[len(buf)-1])
	if pad < 1 || pad > 32 || !bytes.Equal(buf[len(buf)-pad:], bytes.Repeat([]byte{byte(pad)}, pad)) {
		return nil, ErrMessage
	}
	buf = buf[:len(buf)-pad]
	end := len(buf) - len(c.appID)
	if end < 20 || uint64(binary.BigEndian.Uint32(buf[16:20])) != uint64(end-20) || subtle.ConstantTimeCompare(buf[end:], c.appID) != 1 {
		return nil, ErrMessage
	}
	return buf[20:end], nil
}

type Reply struct {
	Encrypt      string
	MsgSignature string
	TimeStamp    int64
	Nonce        string
}

// EncryptReply wraps a custom JSON response with the incoming URL's nonce.
func (c *Crypto) EncryptReply(nonce string, value any) (*Reply, error) {
	data, err := json.Marshal(value)
	if err != nil || nonce == "" || uint64(len(data)) > 1<<32-1 {
		return nil, ErrMessage
	}
	buf := make([]byte, 20, 20+len(data)+len(c.appID)+32)
	if _, err := rand.Read(buf[:16]); err != nil {
		return nil, err
	}
	binary.BigEndian.PutUint32(buf[16:], uint32(len(data)))
	buf = append(buf, data...)
	buf = append(buf, c.appID...)
	pad := 32 - len(buf)%32
	buf = append(buf, bytes.Repeat([]byte{byte(pad)}, pad)...)
	cipher.NewCBCEncrypter(c.block, c.iv).CryptBlocks(buf, buf)
	reply := &Reply{Encrypt: base64.StdEncoding.EncodeToString(buf), TimeStamp: time.Now().Unix(), Nonce: nonce}
	reply.MsgSignature = signature(c.token, strconv.FormatInt(reply.TimeStamp, 10), nonce, reply.Encrypt)
	return reply, nil
}
