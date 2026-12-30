package socketserver

import (
	"backend/game"
	"context"
	"slices"
	"time"
)

type User struct {
	UserID   int64
	Username string
}

type ReconnectEvent struct {
	UserID   int64
	Username string
	Socket   *Socket
}

type DisconnectEvent struct {
	UserID int64
	Socket *Socket
}

type MoveEvent struct {
	UserID int64
	R      int
	C      int
}

type LeaveEvent struct {
	UserID int64
}

const turnSeconds = 30

type GameRoutine struct {
	ctx    context.Context
	cancel context.CancelFunc

	tictactoe      *game.TicTacToe
	UserIDToPlayer map[int64]int
	Users          []User

	ReconnectChan  chan ReconnectEvent
	DisconnectChan chan DisconnectEvent
	MoveChan       chan MoveEvent
	LeaveChan      chan LeaveEvent

	timeLeft int
}

// NewGameRoutine starts a game that ends when ctx is canceled or Stop is called.
func NewGameRoutine(
	ctx context.Context,

	user1ID int64,
	username1 string,

	user2ID int64,
	username2 string,
) *GameRoutine {
	userIDToPlayer := map[int64]int{
		user1ID: 0,
		user2ID: 1,
	}

	ctx, cancel := context.WithCancel(ctx)
	gr := &GameRoutine{
		ctx:    ctx,
		cancel: cancel,

		tictactoe:      game.NewTicTacToe(),
		UserIDToPlayer: userIDToPlayer,
		Users: []User{
			{UserID: user1ID, Username: username1},
			{UserID: user2ID, Username: username2},
		},

		ReconnectChan:  make(chan ReconnectEvent),
		DisconnectChan: make(chan DisconnectEvent),
		MoveChan:       make(chan MoveEvent),
		LeaveChan:      make(chan LeaveEvent),
		timeLeft:       turnSeconds,
	}

	gr.broadcastGame()
	rootWg.Go(gr.run)

	return gr
}

func (gr *GameRoutine) Stop() {
	gr.cancel()
}

func (gr *GameRoutine) run() {
	timer := time.NewTicker(time.Second)
	defer timer.Stop()

	for {
		select {
		case <-gr.ctx.Done():
			gr.fatalEnd()
			return

		case r := <-gr.ReconnectChan:
			gr.reconnect(r)

		case d := <-gr.DisconnectChan:
			if RemoveSocket(d.UserID, d.Socket) {
				gr.disconnect(d.UserID)
			}

		case m := <-gr.MoveChan:
			gr.move(m.UserID, m.R, m.C)

		case l := <-gr.LeaveChan:
			gr.leave(l.UserID)

		case <-timer.C:
			if gr.tictactoe.IsWin() {
				continue
			}
			gr.timeLeft--
			if gr.timeLeft == 0 {
				gr.tictactoe.SwitchPlayer()
				gr.timeLeft = turnSeconds
				gr.broadcastGame()
			}
		}
	}
}

func (gr *GameRoutine) reconnect(event ReconnectEvent) {
	userID, username := event.UserID, event.Username
	if _, ok := gr.UserIDToPlayer[userID]; !ok {
		return
	}

	if event.Socket == nil {
		return
	}
	SetSocket(userID, event.Socket)

	index := slices.IndexFunc(
		gr.Users,
		func(user User) bool {
			return userID == user.UserID
		},
	)
	if index != -1 {
		gr.Users[index].Username = username
		emitToUser(userID, "game broadcast", gr.tictactoe)
		return
	}

	if len(gr.Users) == 1 {
		emitToUser(gr.Users[0].UserID, "other player connected", map[string]any{"player": username})
	}

	emitToUser(userID, "game broadcast", gr.tictactoe)

	gr.Users = append(gr.Users, User{userID, username})
}

func (gr *GameRoutine) disconnect(userID int64) {
	index := slices.IndexFunc(
		gr.Users,
		func(user User) bool {
			return userID == user.UserID
		},
	)
	if index == -1 {
		return
	}

	user := gr.Users[index]
	gr.Users = slices.Delete(gr.Users, index, index+1)
	if len(gr.Users) == 1 {
		emitToUser(gr.Users[0].UserID, "other player disconnected", map[string]any{"player": user.Username})
	}
}

func (gr *GameRoutine) broadcastGame() {
	for _, user := range gr.Users {
		emitToUser(user.UserID, "game broadcast", gr.tictactoe)
	}

}

func (gr *GameRoutine) move(userID int64, r int, c int) {
	player, ok := gr.UserIDToPlayer[userID]
	if !ok {
		return
	}

	if gr.tictactoe.Move(player, r, c) {
		gr.broadcastGame()
	}
}

func (gr *GameRoutine) leave(userID int64) {
	index := slices.IndexFunc(
		gr.Users,
		func(user User) bool {
			return userID == user.UserID
		},
	)
	if index == -1 {
		return
	}

	user := gr.Users[index]
	emitToUser(user.UserID, "left game", nil)
	gr.Users = slices.Delete(gr.Users, index, index+1)
	delete(gr.UserIDToPlayer, userID)

	if len(gr.Users) == 1 {
		emitToUser(gr.Users[0].UserID, "other player left", map[string]any{"player": user.Username})
	}

}

func (gr *GameRoutine) fatalEnd() {
	for _, user := range gr.Users {
		emitToUser(user.UserID, "server ended", nil)
	}
}
