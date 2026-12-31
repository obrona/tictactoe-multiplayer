package socketserver

import (
	"context"
	"testing"
	"time"

	"backend/game"
)

func TestGameSessionEvents(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	o, x := NewSession(1, "Ada"), NewSession(2, "Ben")
	gr := NewGameRoutine(ctx, o, x)
	next := func(s *Session, want string) any {
		t.Helper()
		select {
		case ev := <-s.sendChan:
			if ev.Type != want {
				t.Fatalf("%s got %q, want %q", s.Username, ev.Type, want)
			}
			return ev.Data
		case <-ctx.Done():
			t.Fatalf("waiting for %s on %s", want, s.Username)
			return nil
		}
	}
	board := func(s *Session) game.TicTacToe {
		t.Helper()
		return next(s, "game broadcast").(game.TicTacToe)
	}
	notify := func(want string) {
		t.Helper()
		if got := next(o, want).(map[string]string)["player"]; got != x.Username {
			t.Fatalf("got player %q", got)
		}
	}
	// Leave the first broadcast queued until the board has changed.
	sendEvent(ctx, gr.MoveChan, MoveEvent{o.UserID, []int{0, 0}})
	for _, s := range []*Session{o, x} {
		first := board(s)
		second := board(s)
		if first.Board[0][0] != ' ' || second.Board[0][0] != 'O' {
			t.Fatal("queued boards do not preserve move order")
		}
	}
	sendEvent(ctx, gr.DisconnectChan, DisconnectEvent{x.UserID, x.Username})
	notify("other player disconnected")
	sendEvent(ctx, gr.ReconnectChan, GameRoutineReconnectEvent{ReconnectEvent{x.UserID, x.Username}, x})
	if board(x).Filled != 1 {
		t.Fatal("reconnect lost board")
	}
	notify("other player connected")
	sendEvent(ctx, gr.LeaveChan, LeaveEvent{x.UserID, x.Username})
	notify("other player left")
	sendEvent(ctx, gr.LeaveChan, LeaveEvent{o.UserID, o.Username})
}
