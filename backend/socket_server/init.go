package socketserver

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/coder/websocket"
)

var hub *Hub

func Init(ctx context.Context) {
	hub = NewHub(ctx)
}

func WSHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.CloseNow()

	ctx := hub.ctx
	socket := NewSocket(ctx, conn)
	var userID int64
	var username string
	var registered bool

	socket.OnDisconnect(func() {
		if registered {
			sendEvent(ctx, hub.DisconnectChan, HubDisconnectEvent{userID, username, socket})
		}
	})

	socket.On("register", func(msg json.RawMessage) {
		if registered {
			return
		}
		var reg ReconnectEvent
		if err := json.Unmarshal(msg, &reg); err != nil || reg.Username == "" || reg.UserID < 1 {
			return
		}
		userID, username = reg.UserID, reg.Username
		registered = sendEvent(ctx, hub.ReconnectChan, HubReconnectEvent{userID, username, socket})
	})

	socket.On("leave", func(_ json.RawMessage) {
		if registered {
			sendEvent(ctx, hub.LeaveChan, LeaveEvent{userID, username})
		}
	})

	socket.On("move", func(data json.RawMessage) {
		if !registered {
			return
		}
		var move []int
		if err := json.Unmarshal(data, &move); err != nil || len(move) != 2 {
			return
		}
		sendEvent(ctx, hub.MoveChan, MoveEvent{userID, move})
	})

	socket.On("request match", func(_ json.RawMessage) {
		if registered {
			sendEvent(ctx, hub.RequestMatchChan, RequestMatchEvent{userID})
		}
	})

	socket.Listen()
}

func sendEvent[T any](ctx context.Context, ch chan<- T, event T) bool {
	select {
	case ch <- event:
		return true
	case <-ctx.Done():
		return false
	}
}
