package game

// player 0 is O, player 1 is X
type TicTacToe struct {
	Board         [][]byte `json:"board"`       // ' ' or 'O' or 'X'
	CurrPlayer    int      `json:"curr_player"` // 0 or 1
	Filled        int      `json:"filled"`
	WinningPlayer int      `json:"winning_player"` // -1, 0 or 1. -1 if no winners yet.
	IsDraw        bool     `json:"is_draw"`
}

var dirs [][]int = [][]int{{-1, 0}, {-1, 1}, {0, 1}, {1, 1}}

func inBounds(r int, c int) bool {
	return r >= 0 && r < 3 && c >= 0 && c < 3
}

func NewTicTacToe() *TicTacToe {
	return &TicTacToe{
		Board: [][]byte{
			{' ', ' ', ' '},
			{' ', ' ', ' '},
			{' ', ' ', ' '},
		},
		CurrPlayer:    0,
		Filled:        0,
		WinningPlayer: -1,
	}
}

// return true if move is successful (i.e game state changed) else false
func (t *TicTacToe) Move(player int, r int, c int) bool {
	if player != t.CurrPlayer {
		return false
	}
	if !inBounds(r, c) {
		return false
	}
	if t.Board[r][c] != ' ' {
		return false
	}
	if t.WinningPlayer != -1 || t.IsDraw {
		return false
	}

	var sign byte = ' '
	if player == 0 {
		sign = 'O'
	} else {
		sign = 'X'
	}

	t.Board[r][c] = sign
	t.Filled++
	isWin := t.CheckWin(r, c)
	if isWin {
		t.SetWin(player)
	} else if t.Filled == 9 {
		t.IsDraw = true
	} else {
		t.CurrPlayer = 1 - t.CurrPlayer
	}

	return true
}

// r, c is the last played position.
func (t *TicTacToe) CheckWin(r int, c int) bool {
	var sign byte = t.Board[r][c]
	if sign == ' ' {
		return false
	}

	for _, dir := range dirs {
		cnt := 1
		dr, dc := dir[0], dir[1]

		for cr, cc := r+dr, c+dc; inBounds(cr, cc); cr, cc = cr+dr, cc+dc {
			if t.Board[cr][cc] == sign {
				cnt++
			}
		}

		for cr, cc := r-dr, c-dc; inBounds(cr, cc); cr, cc = cr-dr, cc-dc {
			if t.Board[cr][cc] == sign {
				cnt++
			}
		}

		if cnt == 3 {
			return true
		}
	}

	return false
}

func (t *TicTacToe) SetWin(player int) {
	t.WinningPlayer = player
}

func (t *TicTacToe) SwitchPlayer() {
	t.CurrPlayer = 1 - t.CurrPlayer
}

func (t *TicTacToe) IsWin() bool {
	return t.WinningPlayer != -1
}

func (t *TicTacToe) IsGameDraw() bool {
	return t.IsDraw
}
