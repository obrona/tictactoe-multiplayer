package socketserver

import (
	"context"
	"time"
)

// invariant: only the hub changes the socket.
// writer go routines only receive from sendChan and write to a locally captured socket.

type event struct {
	Type string
	Data any
}

type Session struct {
	UserID      int64
	Username    string
	State       PlayerState
	Socket      *Socket
	GameRoutine *GameRoutine

	sendChan     chan event
	cancelWriter context.CancelFunc
	writerDone   chan struct{}
}

func NewSession(userID int64, username string) *Session {
	return &Session{
		UserID:   userID,
		Username: username,
		State:    Idle,
		sendChan: make(chan event, 64),
	}
}

func (s *Session) SetSocket(socket *Socket) {
	if s.Socket == socket {
		return
	}

	if s.Socket != nil {
		oldSocket := s.Socket
		s.Disconnect(oldSocket)
		oldSocket.conn.CloseNow()
	}

	ctx, cancel := context.WithCancel(socket.ctx)
	done := make(chan struct{})

	s.writerDone = done
	s.cancelWriter = cancel
	s.Socket = socket

	go func() {
		defer close(done)

		for {
			select {
			case <-ctx.Done():
				return

			case ev := <-s.sendChan:
				writeCtx, cancel := context.WithTimeout(
					ctx, 5*time.Second,
				)

				err := socket.Emit(writeCtx, ev.Type, ev.Data)
				cancel()

				if err != nil {
					socket.conn.CloseNow()
					return
				}
			}
		}
	}()
}

func (s *Session) Disconnect(socket *Socket) {
	if s.Socket != socket {
		return
	}

	if s.cancelWriter != nil {
		s.cancelWriter()
		s.cancelWriter = nil
	}

	if s.writerDone != nil {
		<-s.writerDone
		s.writerDone = nil
	}

	s.Socket = nil
}

func (s *Session) Emit(eventType string, data any) bool {
	select {
	case s.sendChan <- event{eventType, data}:
		return true
	default:
		return false
	}
}
