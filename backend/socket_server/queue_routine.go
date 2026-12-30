package socketserver

import (
	"context"
	"slices"
)

type QueueRoutine struct {
	ctx context.Context

	Queue []User // 0 or 1 user.

	ReconnectChan  chan ReconnectEvent
	DisconnectChan chan DisconnectEvent
	LeaveChan      chan LeaveEvent
}

// NewQueueRoutine starts matchmaking until Stop or server shutdown.
func NewQueueRoutine() *QueueRoutine {
	qr := &QueueRoutine{
		ctx:            rootCtx,
		Queue:          make([]User, 0, 1),
		ReconnectChan:  make(chan ReconnectEvent),
		DisconnectChan: make(chan DisconnectEvent),
		LeaveChan:      make(chan LeaveEvent),
	}
	rootWg.Go(qr.run)
	return qr
}

func (qr *QueueRoutine) run() {
	for {
		select {
		case <-qr.ctx.Done():
			qr.fatalEnd()
			return

		case r := <-qr.ReconnectChan:
			qr.reconnect(r)

		case d := <-qr.DisconnectChan:
			if RemoveSocket(d.UserID, d.Socket) {
				qr.disconnect(d.UserID)
			}

		case l := <-qr.LeaveChan:
			qr.leave(l.UserID)

		}
	}
}

func (qr *QueueRoutine) reconnect(event ReconnectEvent) {
	userID, username := event.UserID, event.Username
	if event.Socket == nil {
		return
	}
	SetSocket(userID, event.Socket)

	if len(qr.Queue) > 0 && qr.Queue[0].UserID == userID {
		qr.Queue[0].Username = username
		emitToUser(userID, "queuing", nil)
	} else if len(qr.Queue) == 0 {
		qr.Queue = append(qr.Queue, User{userID, username})
		emitToUser(userID, "in queue", nil)
	} else {
		user2 := qr.Queue[0]
		qr.Queue = slices.Delete(qr.Queue, 0, 1)

		gr := NewGameRoutine(
			rootCtx,

			userID,
			username,

			user2.UserID,
			user2.Username,
		)

		MoveToGame(userID, gr)
		MoveToGame(user2.UserID, gr)
	}
}

func (qr *QueueRoutine) disconnect(userID int64) {
	if len(qr.Queue) > 0 && qr.Queue[0].UserID == userID {
		qr.Queue = slices.Delete(qr.Queue, 0, 1)
	}
}

func (qr *QueueRoutine) leave(userID int64) {
	if len(qr.Queue) > 0 && qr.Queue[0].UserID == userID {
		qr.Queue = slices.Delete(qr.Queue, 0, 1)
		emitToUser(userID, "left queue", nil)
	}
}

func (qr *QueueRoutine) fatalEnd() {
	for _, user := range qr.Queue {
		emitToUser(user.UserID, "server ended", nil)
	}
}
