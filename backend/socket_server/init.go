package socketserver

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type Reconnect struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
}

type Move struct {
	Move []int `json:"move"`
}

var rootCtx context.Context
var rootWg *sync.WaitGroup

var Mu sync.RWMutex
var qr *QueueRoutine
var InGames map[int64]*GameRoutine
var InQueue map[int64]*QueueRoutine

// single source of truth of userID to socket.
// if the same user connect using different sockets, only the most recent socket is used.
var UserIDToSocketMu sync.RWMutex
var UserIDToSocket = make(map[int64]*Socket)

func MoveToGame(userID int64, gr *GameRoutine) {
	Mu.Lock()
	defer Mu.Unlock()

	delete(InQueue, userID)
	InGames[userID] = gr
}

func MoveToQueue(userID int64) {
	Mu.Lock()
	defer Mu.Unlock()

	delete(InGames, userID)
	InQueue[userID] = qr
}

func GetInGame(userID int64) *GameRoutine {
	Mu.RLock()
	defer Mu.RUnlock()
	return InGames[userID]
}

func GetInQueue(userID int64) *QueueRoutine {
	Mu.RLock()
	defer Mu.RUnlock()
	return InQueue[userID]
}

// SetSocket registers the newest connection for a user.
func SetSocket(userID int64, socket *Socket) {
	UserIDToSocketMu.Lock()
	defer UserIDToSocketMu.Unlock()
	UserIDToSocket[userID] = socket
}

// GetSocket returns nil when the user is offline.
func GetSocket(userID int64) *Socket {
	UserIDToSocketMu.RLock()
	defer UserIDToSocketMu.RUnlock()
	return UserIDToSocket[userID]
}

// RemoveSocket ignores disconnects from a connection that has been replaced.
func RemoveSocket(userID int64, socket *Socket) bool {
	UserIDToSocketMu.Lock()
	defer UserIDToSocketMu.Unlock()
	if socket == nil || UserIDToSocket[userID] != socket {
		return false
	}
	delete(UserIDToSocket, userID)
	return true
}

func emitToUser(userID int64, event string, data any) {
	if socket := GetSocket(userID); socket != nil {
		socket.Emit(event, data)
	}
}

func Init(ctx context.Context) {
	rootCtx = context.WithoutCancel(ctx)
	rootWg = &sync.WaitGroup{}

	qr = NewQueueRoutine()
	InGames = make(map[int64]*GameRoutine)
	InQueue = make(map[int64]*QueueRoutine)
}

func WSHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.CloseNow()

	ctx := context.Background()

	hasReceivedIDAndUsername := false
	var userID int64
	var username string
	socket := Socket{conn, make(map[string]Handler), ctx, nil}

	SetSocket(userID, &socket)

	socket.On("register", func(msg json.RawMessage) {
		var reg Reconnect
		wsjson.Read(ctx, conn, reg)
		userID = reg.UserID
		username = reg.Username
		hasReceivedIDAndUsername = true

		if gr := GetInGame(userID); gr != nil {
			gr.ReconnectChan <- ReconnectEvent{userID, username, &socket}
			return
		}

		if qr := GetInQueue(userID); qr != nil {
			qr.ReconnectChan <- ReconnectEvent{userID, username, &socket}
			return
		}

		socket.Emit("init", nil)
	})

	socket.On("queue", func(msg json.RawMessage) {
		if !hasReceivedIDAndUsername {
			return
		}

		if gr := GetInGame(userID); gr != nil {
			return
		}

		if qr := GetInQueue(userID); qr != nil {
			return
		}

		qr.ReconnectChan <- ReconnectEvent{userID, username, &socket}
	})

	socket.On("leave", func(_ json.RawMessage) {
		if !hasReceivedIDAndUsername {
			return
		}

		if gr := GetInGame(userID); gr != nil {
			gr.LeaveChan <- LeaveEvent{userID}
		}

		if qr := GetInQueue(userID); qr != nil {
			qr.LeaveChan <- LeaveEvent{userID}
		}
	})

	socket.On("move", func(msg json.RawMessage) {
		var move []int
		wsjson.Read(ctx, conn, &move)
		if !hasReceivedIDAndUsername {
			return
		}

		if gr := GetInGame(userID); gr != nil {
			gr.MoveChan <- MoveEvent{userID, move[0], move[1]}
		}
	})

	socket.OnDisconnect(func() {
		if !hasReceivedIDAndUsername {
			return
		}

		if gr := GetInGame(userID); gr != nil {
			gr.DisconnectChan <- DisconnectEvent{userID, &socket}
			return
		}

		if qr := GetInQueue(userID); qr != nil {
			qr.DisconnectChan <- DisconnectEvent{userID, &socket}
			return
		}
	})

	socket.Listen()
}
