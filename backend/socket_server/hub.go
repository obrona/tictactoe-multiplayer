package socketserver

import (
	"backend/game"
	"context"
)

// invariant is hub routine is the only emitting events.

type PlayerState int

const (
	Idle PlayerState = iota
	Queuing
	Playing
)

type Session struct {
	UserID      int64
	Username    string
	State       PlayerState
	Socket      *Socket
	GameRoutine *GameRoutine
}

type ReconnectEvent struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
}

type HubReconnectEvent struct {
	UserID   int64
	Username string
	Socket   *Socket
}

type MoveEvent struct {
	UserID int64
	Move   []int
}

type RequestMatchEvent struct {
	UserID int64
}

type LeaveEvent struct {
	UserID   int64
	Username string
}

type HubDisconnectEvent struct {
	UserID   int64
	Username string
	Socket   *Socket
}

type DisconnectEvent struct {
	UserID   int64
	Username string
}

type BroadcastReconnect struct {
	ToUserID          int64
	UsernameReconnect string
}

type BroadcastDisconnect struct {
	ToUserID           int64
	UsernameDisconnect string
}

type BroadcastGameState struct {
	ToUserID  int64
	TictacToe game.TicTacToe
}

type BroadcastLeave struct {
	ToUserID     int64
	UsernameLeft string
}

type Hub struct {
	ctx context.Context

	Sessions map[int64]*Session

	WaitingPlayer *Session

	ReconnectChan    chan HubReconnectEvent
	MoveChan         chan MoveEvent
	RequestMatchChan chan RequestMatchEvent
	LeaveChan        chan LeaveEvent
	DisconnectChan   chan HubDisconnectEvent

	BroadcastReconnectChan  chan BroadcastReconnect
	BroadcastGameStateChan  chan BroadcastGameState
	BroadcastDisconnectChan chan BroadcastDisconnect
	BroadcastLeaveChan      chan BroadcastLeave
}

// NewHub initializes the hub and starts its event loop.
func NewHub(ctx context.Context) *Hub {
	h := &Hub{
		ctx:                     ctx,
		Sessions:                make(map[int64]*Session),
		ReconnectChan:           make(chan HubReconnectEvent),
		MoveChan:                make(chan MoveEvent),
		RequestMatchChan:        make(chan RequestMatchEvent),
		LeaveChan:               make(chan LeaveEvent),
		DisconnectChan:          make(chan HubDisconnectEvent),
		BroadcastReconnectChan:  make(chan BroadcastReconnect),
		BroadcastGameStateChan:  make(chan BroadcastGameState),
		BroadcastDisconnectChan: make(chan BroadcastDisconnect),
		BroadcastLeaveChan:      make(chan BroadcastLeave),
	}

	go h.run()
	return h
}

func (h *Hub) run() {
	for {
		select {
		case <-h.ctx.Done():
			return

		case e := <-h.ReconnectChan:
			h.reconnect(e.UserID, e.Username, e.Socket)

		case e := <-h.MoveChan:
			h.move(e.UserID, e.Move, h.socketFor(e.UserID))

		case e := <-h.RequestMatchChan:
			h.requestMatch(e.UserID, h.socketFor(e.UserID))

		case e := <-h.LeaveChan:
			h.leave(e.UserID, e.Username)

		case e := <-h.DisconnectChan:
			h.disconnect(e.UserID, e.Username, e.Socket)

		case e := <-h.BroadcastReconnectChan:
			Emit(h.socketFor(e.ToUserID), "other player connected", map[string]string{"player": e.UsernameReconnect})

		case e := <-h.BroadcastGameStateChan:
			Emit(h.socketFor(e.ToUserID), "game broadcast", e.TictacToe)

		case e := <-h.BroadcastDisconnectChan:
			Emit(h.socketFor(e.ToUserID), "other player disconnected", map[string]string{"player": e.UsernameDisconnect})

		case e := <-h.BroadcastLeaveChan:
			Emit(h.socketFor(e.ToUserID), "other player left", map[string]string{"player": e.UsernameLeft})
		}
	}
}

func (h *Hub) socketFor(userID int64) *Socket {
	if session := h.Sessions[userID]; session != nil {
		return session.Socket
	}
	return nil
}

func (h *Hub) reconnect(userID int64, username string, socket *Socket) {
	session, ok := h.Sessions[userID]
	if !ok {
		h.Sessions[userID] = &Session{
			userID,
			username,
			Idle,
			socket,
			nil,
		}
		Emit(socket, "idle", nil)
		return
	}

	session.Socket = socket // update the socket

	switch session.State {
	case Playing:
		Emit(socket, "playing", nil) // game state update comes later
		sendEvent(h.ctx, session.GameRoutine.ReconnectChan, ReconnectEvent{userID, username})

	case Queuing:
		Emit(socket, "queuing", nil)

	case Idle:
		Emit(socket, "idle", nil)
	}
}

func (h *Hub) disconnect(userID int64, username string, socket *Socket) {
	session, ok := h.Sessions[userID]
	if !ok || session.Socket != socket {
		return
	}

	switch session.State {
	case Playing:
		sendEvent(h.ctx, session.GameRoutine.DisconnectChan, DisconnectEvent{userID, username})
	case Queuing:
		h.WaitingPlayer.State = Idle
		h.WaitingPlayer = nil
	case Idle:
	}

	session.Socket = nil
}

func (h *Hub) requestMatch(userID int64, socket *Socket) {
	session, ok := h.Sessions[userID]
	if !ok {
		return
	}

	session.Socket = socket

	if session.State == Idle {
		if h.WaitingPlayer == nil {
			session.State = Queuing
			h.WaitingPlayer = session
			Emit(socket, "queuing", nil)
			return
		}

		gr := NewGameRoutine(
			h.ctx,
			h,
			userID,
			h.WaitingPlayer.UserID,
		)

		session.GameRoutine = gr
		session.State = Playing

		h.WaitingPlayer.GameRoutine = gr
		h.WaitingPlayer.State = Playing

		h.WaitingPlayer = nil
	}
}

func (h *Hub) move(userID int64, move []int, socket *Socket) {
	session, ok := h.Sessions[userID]
	if !ok {
		return
	}

	session.Socket = socket

	if session.State == Playing {
		sendEvent(h.ctx, session.GameRoutine.MoveChan, MoveEvent{userID, move})
	}
}

func (h *Hub) leave(userID int64, username string) {
	session, ok := h.Sessions[userID]
	if !ok {
		return
	}

	switch session.State {
	case Playing:
		sendEvent(h.ctx, session.GameRoutine.LeaveChan, LeaveEvent{userID, username})
	case Queuing:
		h.WaitingPlayer = nil
	}

	session.State = Idle
	session.GameRoutine = nil

	Emit(session.Socket, "idle", nil)
}
