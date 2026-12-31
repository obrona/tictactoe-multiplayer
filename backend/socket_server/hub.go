package socketserver

import "context"

type PlayerState int

const (
	Idle PlayerState = iota
	Queuing
	Playing
)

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

// Hub owns session lifecycle and matchmaking.
type Hub struct {
	ctx context.Context

	Sessions map[int64]*Session

	WaitingPlayer *Session

	ReconnectChan    chan HubReconnectEvent
	MoveChan         chan MoveEvent
	RequestMatchChan chan RequestMatchEvent
	LeaveChan        chan LeaveEvent
	DisconnectChan   chan HubDisconnectEvent
}

// NewHub initializes the hub and starts its event loop.
func NewHub(ctx context.Context) *Hub {
	h := &Hub{
		ctx:              ctx,
		Sessions:         make(map[int64]*Session),
		ReconnectChan:    make(chan HubReconnectEvent),
		MoveChan:         make(chan MoveEvent),
		RequestMatchChan: make(chan RequestMatchEvent),
		LeaveChan:        make(chan LeaveEvent),
		DisconnectChan:   make(chan HubDisconnectEvent),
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
			h.move(e.UserID, e.Move)

		case e := <-h.RequestMatchChan:
			h.requestMatch(e.UserID)

		case e := <-h.LeaveChan:
			h.leave(e.UserID, e.Username)

		case e := <-h.DisconnectChan:
			h.disconnect(e.UserID, e.Username, e.Socket)
		}
	}
}

func (h *Hub) reconnect(userID int64, username string, socket *Socket) {
	session, ok := h.Sessions[userID]
	if !ok {
		session := NewSession(userID, username)
		session.SetSocket(socket)
		h.Sessions[userID] = session
		session.Emit("idle", nil)

		return
	}

	session.SetSocket(socket)

	switch session.State {
	case Playing:
		session.Emit("playing", nil) // game state update comes later
		sendEvent(h.ctx, session.GameRoutine.ReconnectChan, GameRoutineReconnectEvent{ReconnectEvent{userID, username}, session})

	case Queuing:
		session.Emit("queuing", nil)

	case Idle:
		session.Emit("idle", nil)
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

	session.Disconnect(socket)
}

func (h *Hub) requestMatch(userID int64) {
	session, ok := h.Sessions[userID]
	if !ok {
		return
	}

	if session.State == Idle {
		if h.WaitingPlayer == nil {
			session.State = Queuing
			h.WaitingPlayer = session
			session.Emit("queuing", nil)
			return
		}

		gr := NewGameRoutine(h.ctx, session, h.WaitingPlayer)

		session.GameRoutine = gr
		session.State = Playing

		h.WaitingPlayer.GameRoutine = gr
		h.WaitingPlayer.State = Playing

		h.WaitingPlayer = nil
	}
}

func (h *Hub) move(userID int64, move []int) {
	session, ok := h.Sessions[userID]
	if !ok {
		return
	}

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
		if !sendEvent(h.ctx, session.GameRoutine.LeaveChan, LeaveEvent{userID, username}) {
			// if cannot deliver message, keep the state consistent
			return
		}
	case Queuing:
		h.WaitingPlayer = nil
	}

	session.State = Idle
	session.GameRoutine = nil

	session.Emit("idle", nil)
}
