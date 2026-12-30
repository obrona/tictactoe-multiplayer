package socketserver

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type pipeResponse struct {
	*httptest.ResponseRecorder
	conn net.Conn
	r    *bufio.Reader
}

func (w pipeResponse) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	buf := bufio.NewWriter(w.conn)
	buf.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
	w.Header().Write(buf)
	buf.WriteString("\r\n")
	if err := buf.Flush(); err != nil {
		return nil, nil, err
	}
	return w.conn, bufio.NewReadWriter(w.r, bufio.NewWriter(w.conn)), nil
}

func TestHandlerEvents(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	serverCtx, stop := context.WithCancel(ctx)
	defer stop()
	old := hub
	hub = &Hub{
		ctx:              serverCtx,
		ReconnectChan:    make(chan HubReconnectEvent),
		MoveChan:         make(chan MoveEvent),
		LeaveChan:        make(chan LeaveEvent),
		RequestMatchChan: make(chan RequestMatchEvent),
		DisconnectChan:   make(chan HubDisconnectEvent),
	}
	client, server := net.Pipe()
	done := make(chan struct{})
	defer func() {
		stop()
		client.Close()
		server.Close()
		<-done
		hub = old
	}()
	go func() {
		defer close(done)
		reader := bufio.NewReader(server)
		req, err := http.ReadRequest(reader)
		if err != nil {
			t.Error(err)
			return
		}
		WSHandler(pipeResponse{httptest.NewRecorder(), server, reader}, req)
	}()
	transport := &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) { return client, nil }}
	conn, _, err := websocket.Dial(ctx, "ws://test/ws", &websocket.DialOptions{HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	write := func(msg string) {
		t.Helper()
		if err := conn.Write(ctx, websocket.MessageText, []byte(msg)); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"type":"leave"}`)
	write(`{"type":"move","data":[0,0]}`)
	write(`{"type":"request match"}`)
	write(`{"type":"register","data":{"username":"Ada"}}`)
	write(`{"type":"register","data":{"user_id":null,"username":"Ada"}}`)
	write(`{"type":"register","data":{"user_id":-1,"username":"Ada"}}`)
	write(`{"type":"register","data":{"user_id":0,"username":"Ada"}}`)
	write(`{"type":"register","data":{"user_id":1,"username":"Ada"}}`)
	select {
	case e := <-hub.ReconnectChan:
		if e.UserID != 1 || e.Username != "Ada" || e.Socket == nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("registration timed out")
	}
	write(`{"type":"register","data":{"user_id":8,"username":"Bob"}}`)
	write(`{"type":"move","data":[1]}`)
	write(`{"type":"move","data":[1,2]}`)
	select {
	case e := <-hub.MoveChan:
		if e.UserID != 1 || len(e.Move) != 2 || e.Move[0] != 1 || e.Move[1] != 2 {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("move timed out")
	}
	write(`{"type":"leave"}`)
	select {
	case e := <-hub.LeaveChan:
		if e.UserID != 1 || e.Username != "Ada" {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("leave timed out")
	}
	stop()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("shutdown timed out")
	}
}

func TestDisconnectAfterReconnect(t *testing.T) {
	old, current := &Socket{}, &Socket{}
	session := &Session{Socket: current}
	h := &Hub{Sessions: map[int64]*Session{7: session}}
	h.disconnect(7, "Ada", old)
	if session.Socket != current {
		t.Fatal("old disconnect cleared current socket")
	}
	h.disconnect(7, "Ada", current)
	if session.Socket != nil {
		t.Fatal("current socket still connected")
	}
}
