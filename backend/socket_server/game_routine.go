package socketserver

import (
	"backend/game"
	"context"
	"time"
)

const turnSeconds = 30

type GameRoutine struct {
	ctx context.Context

	ReconnectChan  chan ReconnectEvent
	MoveChan       chan MoveEvent
	LeaveChan      chan LeaveEvent
	DisconnectChan chan DisconnectEvent

	TicTacToe      game.TicTacToe
	UserIDToPlayer map[int64]int

	Time  int
	Timer *time.Ticker

	Hub *Hub
}

// NewGameRoutine starts a game with playerO moving first.
func NewGameRoutine(ctx context.Context, hub *Hub, playerO, playerX int64) *GameRoutine {
	gr := &GameRoutine{
		ctx:            ctx,
		ReconnectChan:  make(chan ReconnectEvent),
		MoveChan:       make(chan MoveEvent),
		LeaveChan:      make(chan LeaveEvent),
		DisconnectChan: make(chan DisconnectEvent),
		TicTacToe:      *game.NewTicTacToe(),
		UserIDToPlayer: map[int64]int{playerO: 0, playerX: 1},
		Time:           turnSeconds,
		Timer:          time.NewTicker(time.Second),
		Hub:            hub,
	}

	go gr.run()
	return gr
}

func (gr *GameRoutine) run() {
	defer gr.Timer.Stop()

	for k := range gr.UserIDToPlayer {
		sendEvent(gr.ctx, gr.Hub.BroadcastGameStateChan, BroadcastGameState{k, gr.TicTacToe})
	}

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
			if len(gr.UserIDToPlayer) == 0 {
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
				for k := range gr.UserIDToPlayer {
					sendEvent(gr.ctx, gr.Hub.BroadcastGameStateChan, BroadcastGameState{k, gr.TicTacToe})
				}
			}
		}
	}
}

func (gr *GameRoutine) reconnect(r ReconnectEvent) {
	_, ok := gr.UserIDToPlayer[r.UserID]
	if !ok {
		return
	}

	sendEvent(gr.ctx, gr.Hub.BroadcastGameStateChan, BroadcastGameState{r.UserID, gr.TicTacToe})

	for k := range gr.UserIDToPlayer {
		if k == r.UserID {
			continue
		}

		sendEvent(gr.ctx, gr.Hub.BroadcastReconnectChan, BroadcastReconnect{k, r.Username})
		break

	}
}

func (gr *GameRoutine) disconnect(d DisconnectEvent) {
	_, ok := gr.UserIDToPlayer[d.UserID]
	if !ok {
		return
	}

	for k := range gr.UserIDToPlayer {
		if k == d.UserID {
			continue
		}

		sendEvent(gr.ctx, gr.Hub.BroadcastDisconnectChan, BroadcastDisconnect{k, d.Username})
		break

	}
}

func (gr *GameRoutine) move(m MoveEvent) {
	player, ok := gr.UserIDToPlayer[m.UserID]
	if !ok {
		return
	}

	res := gr.TicTacToe.Move(player, m.Move[0], m.Move[1])
	if gr.TicTacToe.IsWin() || gr.TicTacToe.IsGameDraw() {
		gr.Timer.Stop()
	}

	if res {
		for k := range gr.UserIDToPlayer {
			sendEvent(gr.ctx, gr.Hub.BroadcastGameStateChan, BroadcastGameState{k, gr.TicTacToe})
		}
		gr.Time = 30
	}
}

func (gr *GameRoutine) leave(l LeaveEvent) {
	_, ok := gr.UserIDToPlayer[l.UserID]
	if !ok {
		return
	}

	for k := range gr.UserIDToPlayer {
		if k == l.UserID {
			continue
		}

		sendEvent(gr.ctx, gr.Hub.BroadcastLeaveChan, BroadcastLeave{k, l.Username})
	}

	delete(gr.UserIDToPlayer, l.UserID)
}
