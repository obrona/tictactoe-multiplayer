export type CellValue = " " | "O" | "X"

export type PlayerStatus = "connected" | "disconnected" | "left"

export interface GameSnapshot {
  board: CellValue[][]
  curr_player: number
  filled: number
  winning_player: number
  is_draw: boolean
  time: number
  user_id_to_player: Record<string, number>
  user_id_to_status: Record<string, PlayerStatus>
  user_id_to_username: Record<string, string>
}

export class TicTacToe {
  board: CellValue[][]
  currPlayer: number
  filled: number
  winningPlayer: number
  isDraw: boolean
  userIDtoPlayer: Map<number, number>
  userIDtoStatus = new Map<number, PlayerStatus>()
  userIDtoUsername: Map<number, string>
  time: number
  timerID: number
 

  updateFn: () => void

  constructor(updateFn: () => void) {
    this.board = [[' ', ' ', ' '], [' ', ' ', ' '], [' ', ' ', ' ']]
    this.currPlayer = 0
    this.filled = 0
    this.winningPlayer = -1
    this.isDraw = false
    this.time = 0
    this.userIDtoPlayer = new Map<number, number>()
    this.userIDtoUsername = new Map<number, string>()
    this.updateFn = updateFn
    this.timerID = -1
  }

  setGameFromSnapshot(data: GameSnapshot) {
    this.board = data.board
    this.currPlayer = data.curr_player
    this.filled = data.filled
    this.winningPlayer = data.winning_player
    this.isDraw = data.is_draw
    this.userIDtoPlayer = new Map(
      Object.entries(data.user_id_to_player).map(([id, player]) => [Number(id), player])
    )
    this.userIDtoUsername = new Map(
      Object.entries(data.user_id_to_username).map(([id, name]) => [Number(id), name])
    )
    this.userIDtoStatus = new Map(
      Object.entries(data.user_id_to_status).map(([id, status]) => [Number(id), status])
    )
    this.stopTimer()
    this.time = data.time
    this.scheduleTick()
    this.updateFn()
  }

  setPlayerStatus(username: string, status: PlayerStatus) {
    for (const [id, name] of this.userIDtoUsername) {
      if (name === username) {
        this.userIDtoStatus.set(id, status)
        this.updateFn()
        return
      }
    }
  }

  stopTimer() {
    clearTimeout(this.timerID)
    this.timerID = -1
  }

  scheduleTick() {
    if (this.time <= 0 || this.winningPlayer !== -1 || this.isDraw) return
    this.timerID = setTimeout(() => {
      this.time--
      this.scheduleTick()
      this.updateFn()
    }, 1000)
  }
}
