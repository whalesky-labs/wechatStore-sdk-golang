// Package callback verifies WeChat notifications and decodes typed shop events.
package callback

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"sync"
)

var ErrMessage = errors.New("wechatstore: invalid callback message")

// Message contains the plaintext body, including unknown fields and events.
type Message struct {
	Name  string
	Event any
	Raw   []byte
}

func unmarshal(data []byte, target any) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '<' {
		return xml.Unmarshal(data, target)
	}
	return json.Unmarshal(data, target)
}

// Parse decodes an already authenticated JSON or XML payload.
func Parse(data []byte) (*Message, error) {
	var header struct {
		Event      string
		LowerEvent string `json:"event" xml:"event"`
		InfoType   string
	}
	if unmarshal(data, &header) != nil {
		return nil, ErrMessage
	}
	name := header.Event
	if name == "" {
		name = header.InfoType
	}
	if name == "" {
		name = header.LowerEvent
	}
	if name == "" {
		return nil, ErrMessage
	}
	msg := &Message{Name: name, Raw: bytes.Clone(data), Event: newEvent(name)}
	if msg.Event != nil && unmarshal(data, msg.Event) != nil {
		return nil, ErrMessage
	}
	return msg, nil
}

type Handler func(context.Context, *Message) error

// Dispatcher runs event-specific handlers before wildcard handlers, in registration order.
type Dispatcher struct {
	mu        sync.RWMutex
	listeners map[string][]Handler
}

func (d *Dispatcher) On(name string, h Handler) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.listeners == nil {
		d.listeners = make(map[string][]Handler)
	}
	d.listeners[name] = append(d.listeners[name], h)
}

func (d *Dispatcher) Dispatch(ctx context.Context, msg *Message) error {
	if msg == nil || msg.Name == "" {
		return ErrMessage
	}
	d.mu.RLock()
	handlers := append([]Handler(nil), d.listeners[msg.Name]...)
	if msg.Name != "*" {
		handlers = append(handlers, d.listeners["*"]...)
	}
	d.mu.RUnlock()
	for _, handler := range handlers {
		if err := handler(ctx, msg); err != nil {
			return err
		}
	}
	return nil
}
