package socketserver

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type Event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type Handler func(json.RawMessage)

type Socket struct {
	conn     *websocket.Conn
	handlers map[string]Handler
	ctx      context.Context

	disconnectHandler func()
}

func (s *Socket) On(event string, handler Handler) error {
	if _, exists := s.handlers[event]; exists {
		return errors.New("A handler already exists for this event type")
	}
	s.handlers[event] = handler
	return nil
}

func (s *Socket) OnDisconnect(dfunc func()) {
	s.disconnectHandler = dfunc
}

func (s *Socket) Emit(event string, data any) error {
	return wsjson.Write(
		s.ctx,
		s.conn,
		map[string]any{
			"type": event,
			"data": data,
		})
}

// only gorountine listening to the connection.
func (s *Socket) Listen() {
	for {
		var event Event
		if err := wsjson.Read(s.ctx, s.conn, &event); err != nil {
			s.disconnectHandler()
			return
		}

		handler, exists := s.handlers[event.Type]
		if !exists {
			continue
		}

		handler(event.Data)
	}
}

func (s *Socket) ClearAllHandlers() {
	clear(s.handlers)
}

// remember to register handlers at the start before Listen
