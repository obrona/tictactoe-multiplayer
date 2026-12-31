package socketserver

import (
	"backend/api"
	"backend/utils"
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

	claims := r.Context().Value(api.UserKey).(*utils.UserClaims)

	ctx := hub.ctx
	socket := NewSocket(ctx, conn)
	var userID int64 = claims.UserID
	var username string = claims.Username

	sendEvent(hub.ctx, hub.ReconnectChan, HubReconnectEvent{userID, username, socket})

	socket.OnDisconnect(func() {
		sendEvent(ctx, hub.DisconnectChan, HubDisconnectEvent{userID, username, socket})
	})

	socket.On("reconnect", func(_ json.RawMessage) {
		sendEvent(ctx, hub.ReconnectChan, HubReconnectEvent{userID, username, socket})
	})

	socket.On("leave", func(_ json.RawMessage) {
		sendEvent(ctx, hub.LeaveChan, LeaveEvent{userID, username})
	})

	socket.On("move", func(data json.RawMessage) {
		var move []int
		if err := json.Unmarshal(data, &move); err != nil || len(move) != 2 {
			return
		}
		sendEvent(ctx, hub.MoveChan, MoveEvent{userID, move})
	})

	socket.On("request match", func(_ json.RawMessage) {
		sendEvent(ctx, hub.RequestMatchChan, RequestMatchEvent{userID})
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
