package socketserver

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"testing/synctest"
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
	board := func(s *Session, xStatus string) game.TicTacToe {
		t.Helper()
		snapshot := next(s, "game broadcast").(gameSnapshot)
		if !maps.Equal(snapshot.UserIDToPlayer, map[int64]int{o.UserID: 0, x.UserID: 1}) {
			t.Fatalf("unexpected player assignments: %v", snapshot.UserIDToPlayer)
		}
		if !maps.Equal(snapshot.UserIDToStatus, map[int64]string{o.UserID: "connected", x.UserID: xStatus}) {
			t.Fatalf("unexpected statuses: %v, want Ben %s", snapshot.UserIDToStatus, xStatus)
		}
		return snapshot.TicTacToe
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
		first := board(s, "connected")
		second := board(s, "connected")
		if first.Board[0][0] != " " || second.Board[0][0] != "O" {
			t.Fatal("queued boards do not preserve move order")
		}
	}
	sendEvent(ctx, gr.DisconnectChan, DisconnectEvent{x.UserID, x.Username})
	notify("other player disconnected")
	sendEvent(ctx, gr.ReconnectChan, GameRoutineReconnectEvent{ReconnectEvent{x.UserID, x.Username}, x})
	if board(x, "connected").Filled != 1 {
		t.Fatal("reconnect lost board")
	}
	board(o, "connected")
	notify("other player connected")
	sendEvent(ctx, gr.LeaveChan, LeaveEvent{x.UserID, x.Username})
	notify("other player left")
	// A reconnect must still recover the departure from the next snapshot.
	sendEvent(ctx, gr.DisconnectChan, DisconnectEvent{o.UserID, o.Username})
	sendEvent(ctx, gr.ReconnectChan, GameRoutineReconnectEvent{ReconnectEvent{o.UserID, o.Username}, o})
	board(o, "left")
	sendEvent(ctx, gr.LeaveChan, LeaveEvent{o.UserID, o.Username})
}

func TestGameSnapshotJSON(t *testing.T) {
	gr := GameRoutine{
		Time:           17,
		UserIDToStatus: map[int64]string{42: "connected", 73: "disconnected"},
		TicTacToe:      *game.NewTicTacToe(),
		UserIDToPlayer: map[int64]int{42: 0, 73: 1},
	}
	gr.TicTacToe.Move(0, 0, 0)
	gr.TicTacToe.Move(1, 0, 1)
	snapshot := gr.snapshot()
	delete(gr.UserIDToPlayer, 73)
	gr.UserIDToStatus[73] = "left"

	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Time     int               `json:"time"`
		Board    [][]string        `json:"board"`
		Statuses map[string]string `json:"user_id_to_status"`
		Players  map[string]int    `json:"user_id_to_player"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(payload.Statuses, map[string]string{"42": "connected", "73": "disconnected"}) {
		t.Fatalf("queued statuses changed: %s", data)
	}
	if payload.Time != 17 || len(payload.Board) != 3 || !slices.Equal(payload.Board[0], []string{"O", "X", " "}) || !maps.Equal(payload.Players, map[string]int{"42": 0, "73": 1}) {
		t.Fatalf("unexpected game broadcast: %s", data)
	}
}

func TestTurnTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		o, x := NewSession(1, "Ada"), NewSession(2, "Ben")
		gr := NewGameRoutine(ctx, o, x)
		check := func(player, seconds int) {
			t.Helper()
			state := (<-o.sendChan).Data.(gameSnapshot)
			if state.CurrPlayer != player || state.Time != seconds {
				t.Fatalf("got player %d with %ds, want player %d with %ds", state.CurrPlayer, state.Time, player, seconds)
			}
		}
		check(0, turnSeconds)
		time.Sleep(3500 * time.Millisecond)
		gr.ReconnectChan <- GameRoutineReconnectEvent{ReconnectEvent{o.UserID, o.Username}, o}
		check(0, turnSeconds-3)
		gr.MoveChan <- MoveEvent{o.UserID, []int{0, 0}}
		check(1, turnSeconds)
		start := time.Now()
		check(0, turnSeconds)
		if elapsed := time.Since(start); elapsed != turnSeconds*time.Second {
			t.Fatalf("turn lasted %v", elapsed)
		}
	})
}
