package socketserver

import (
	"backend/game"
	"context"
	"maps"
	"slices"
	"time"
)

const turnSeconds = 30

type GameRoutineReconnectEvent struct {
	ReconnectEvent
	Session *Session
}

type GameRoutine struct {
	ctx context.Context

	ReconnectChan  chan GameRoutineReconnectEvent
	MoveChan       chan MoveEvent
	LeaveChan      chan LeaveEvent
	DisconnectChan chan DisconnectEvent

	TicTacToe        game.TicTacToe
	UserIDToPlayer   map[int64]int
	UserIDToUsername map[int64]string
	UserIDToSession  map[int64]*Session
	UserIDToStatus   map[int64]string

	Time  int
	Timer *time.Ticker
}

// NewGameRoutine starts a game with playerO moving first.
func NewGameRoutine(ctx context.Context, playerO, playerX *Session) *GameRoutine {
	gr := &GameRoutine{
		ctx:            ctx,
		ReconnectChan:  make(chan GameRoutineReconnectEvent),
		MoveChan:       make(chan MoveEvent),
		LeaveChan:      make(chan LeaveEvent),
		DisconnectChan: make(chan DisconnectEvent),

		TicTacToe: *game.NewTicTacToe(),

		UserIDToPlayer:   map[int64]int{playerO.UserID: 0, playerX.UserID: 1},
		UserIDToUsername: map[int64]string{playerO.UserID: playerO.Username, playerX.UserID: playerX.Username},
		UserIDToStatus:   map[int64]string{playerO.UserID: "connected", playerX.UserID: "connected"},
		UserIDToSession:  map[int64]*Session{playerO.UserID: playerO, playerX.UserID: playerX},

		Time:  turnSeconds,
		Timer: time.NewTicker(time.Second),
	}

	go gr.run()
	return gr
}

func (gr *GameRoutine) run() {
	defer gr.Timer.Stop()

	gr.broadcast()

	for {
		select {
		case <-gr.ctx.Done():
			return

		case r := <-gr.ReconnectChan:
			gr.reconnect(r)

		case m := <-gr.MoveChan:
			gr.move(m)

		case d := <-gr.DisconnectChan:
			gr.disconnect(d)

		case l := <-gr.LeaveChan:
			gr.leave(l)
			if gr.NoPlayersLeft() {
				return
			}

		case <-gr.Timer.C:
			if gr.TicTacToe.IsWin() || gr.TicTacToe.IsGameDraw() {
				continue
			}

			gr.Time--
			if gr.Time == 0 {
				gr.Time = turnSeconds
				gr.TicTacToe.SwitchPlayer()
				gr.broadcast()
			}
		}
	}
}

type gameSnapshot struct {
	game.TicTacToe
	Time             int              `json:"time"`
	UserIDToPlayer   map[int64]int    `json:"user_id_to_player"`
	UserIDToUsername map[int64]string `json:"user_id_to_username"`
	UserIDToStatus   map[int64]string `json:"user_id_to_status"`
}

// Writers may serialize a queued snapshot after a move or a player leaving.
func (gr *GameRoutine) snapshot() gameSnapshot {
	state := gr.TicTacToe
	state.Board = slices.Clone(state.Board)
	for i, row := range state.Board {
		state.Board[i] = slices.Clone(row)
	}

	return gameSnapshot{
		TicTacToe:        state,
		Time:             gr.Time,
		UserIDToPlayer:   maps.Clone(gr.UserIDToPlayer),
		UserIDToUsername: gr.UserIDToUsername,
		UserIDToStatus:   maps.Clone(gr.UserIDToStatus),
	}
}

func (gr *GameRoutine) broadcast() {
	state := gr.snapshot()
	for _, session := range gr.UserIDToSession {
		session.Emit("game broadcast", state)
	}
}

func (gr *GameRoutine) notifyOpponent(userID int64, eventType, username string) {
	for id, session := range gr.UserIDToSession {
		if id != userID {
			session.Emit(eventType, map[string]string{"player": username})
		}
	}
}

func (gr *GameRoutine) reconnect(r GameRoutineReconnectEvent) {
	if status, ok := gr.UserIDToStatus[r.UserID]; !ok || status == "left" {
		return
	}
	gr.UserIDToSession[r.UserID] = r.Session
	gr.UserIDToStatus[r.UserID] = "connected"

	gr.broadcast()
	gr.notifyOpponent(r.UserID, "other player connected", r.Username)
}

func (gr *GameRoutine) disconnect(d DisconnectEvent) {
	if gr.UserIDToStatus[d.UserID] != "connected" {
		return
	}
	// Keep the player's seat, but skip broadcasts until they reconnect.
	delete(gr.UserIDToSession, d.UserID)
	gr.UserIDToStatus[d.UserID] = "disconnected"

	gr.notifyOpponent(d.UserID, "other player disconnected", d.Username)
}

func (gr *GameRoutine) move(m MoveEvent) {
	player, ok := gr.UserIDToPlayer[m.UserID]
	if !ok || gr.UserIDToStatus[m.UserID] != "connected" {
		return
	}

	if !gr.TicTacToe.Move(player, m.Move[0], m.Move[1]) {
		return
	}
	if gr.TicTacToe.IsWin() || gr.TicTacToe.IsGameDraw() {
		gr.Timer.Stop()
	} else {
		gr.Time = turnSeconds
		gr.Timer.Reset(time.Second)
	}
	gr.broadcast()
}

func (gr *GameRoutine) leave(l LeaveEvent) {
	_, ok := gr.UserIDToPlayer[l.UserID]
	if !ok {
		return
	}

	delete(gr.UserIDToSession, l.UserID)
	gr.UserIDToStatus[l.UserID] = "left"

	gr.notifyOpponent(l.UserID, "other player left", l.Username)
}

func (gr *GameRoutine) NoPlayersLeft() bool {
	cnt := 0
	for _, s := range gr.UserIDToStatus {
		if s == "left" {
			cnt++
		}
	}
	return cnt == 2
}
