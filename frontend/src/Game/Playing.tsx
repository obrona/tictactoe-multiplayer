import { AuthContext } from "@/Auth/Auth"
import { Card } from "@/components/ui/card"
import type { CellValue, PlayerStatus, TicTacToe, WinningData } from "@/hooks/tictactoeGame"
import { useContext } from "react"
import { GameContext } from "./GamePage"
import { Button } from "@/components/ui/button"

interface GameHeaderProps {
  time: number
  me: string
  opponent: string
  opponentStatus: PlayerStatus | undefined
  whoseTurn: "me" | "opponent" | null
  winner: "me" | "opponent" | undefined
  isDraw: boolean
}

function GameHeader(props: GameHeaderProps) {
  const { time, me, opponent, opponentStatus, whoseTurn, winner, isDraw } = props
  
  const turnDot = (
    <span className="inline-block size-2 shrink-0 rounded-full bg-green-500" />
  )

  return (
    <div className="flex w-full max-w-md flex-col items-center">
      {winner &&
        <div className="font-medium text-lg">
          {winner === "me" ? "You won!" : "You lost!"}
        </div>
      }
      {isDraw && <div className="font-medium text-lg">Draw</div>}
      <div className="grid w-full max-w-md grid-cols-[1fr_auto_1fr] items-start gap-3">
        <div className="flex min-w-0 items-center gap-2">
          {whoseTurn === "me" && turnDot}
          <span className="truncate text-lg font-medium">{me}</span>
        </div>

        <div className="text-lg font-medium tabular-nums">{time}s</div>

        <div className="min-w-0 text-right">
          <div className="flex items-center justify-end gap-2">
            {whoseTurn === "opponent" && turnDot}
            <span className="truncate text-lg font-medium">{opponent}</span>
          </div>
          <div className="text-xs opacity-60">{opponentStatus}</div>
        </div>
      </div>
    </div>
  )
}

interface CellProps {
  pos: number[]
  element: CellValue
  myTurn: boolean
  mySign: "O" | "X"
  onClick(r: number, c: number): void
  direction?: WinningData["direction"]
}

const lineStyles = {
  horizontal: "",
  vertical: "rotate-90",
  "diagonal down": "rotate-45 scale-x-[1.4142]",
  "diagonal up": "-rotate-45 scale-x-[1.4142]",
}

export function Cell({ pos, element, myTurn, mySign, onClick, direction }: CellProps) {
  const [r, c] = pos
  const canPlay = myTurn && element === " "

  return (
    <button
      type="button"
      disabled={!canPlay}
      onClick={() => onClick(r, c)}
      className={`group relative grid place-items-center after:absolute after:inset-0 after:border-foreground/20 text-5xl font-medium enabled:cursor-pointer sm:text-6xl ${r < 2 ? "after:border-b-2" : ""} ${c < 2 ? "after:border-r-2" : ""}`}
    >
      {canPlay ? (
        <span
          className="text-gray-400 opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100"
        >
          {mySign}
        </span>
      ) : element}

      {direction && (
        <span
          className={`absolute left-1/2 top-1/2 z-10 h-1 w-[calc(100%+2px)] -translate-x-1/2 -translate-y-1/2 bg-red-500 ${lineStyles[direction]}`}
        />
      )}
    </button>
  )
}

interface BoardProps {
  game: TicTacToe
  requestMove(r: number, c: number): void
}

function Board({ game, requestMove }: BoardProps) {
  const auth = useContext(AuthContext)

  const winningLine = game.getWinningData()

  const myTurn = !game.isDraw && game.winningPlayer === -1 && game.userIDtoPlayer.get(auth.user!.user_id) === game.currPlayer
  const mySign = game.userIDtoPlayer.get(auth.user!.user_id) === 0 ? "O" : "X"

  return (
    <Card className="grid aspect-square w-full max-w-md grid-rows-3 grid-cols-3 gap-0 p-4">
      {Array.from({length: 9}, (_, i) => {
        const [r, c] = [Math.floor(i / 3), i % 3]
        const isWinningCell = winningLine?.winningCells.some(([rr, cc]) => r === rr && c === cc)

        return(
          <Cell 
            key={i} 
            element={game.board[r][c]}
            pos={[r, c]}
            myTurn={myTurn}
            mySign={mySign}
            onClick={requestMove}
            direction={isWinningCell ? winningLine?.direction : undefined}
          />
        )
      })}
    </Card >
  )
}

export function Playing() {
  const auth = useContext(AuthContext)
 
  const gameState = useContext(GameContext)
  const { game, leave } = gameState

  const me = auth.user!
  const opponent = Array.from(game.userIDtoUsername).find(([id]) => id !== me.user_id)

  function getPlayerRole(player: number) {
    for (const [id, playerNumber] of game.userIDtoPlayer) {
      if (playerNumber === player) return id === me.user_id ? "me" : "opponent"
    }
  }

  const whoseTurn = game.isDraw || game.winningPlayer !== -1
    ? null
    : getPlayerRole(game.currPlayer) ?? null
  const winner = getPlayerRole(game.winningPlayer)

  return (
    <div className="relative flex min-h-screen w-full flex-col items-center gap-6 px-4 pt-16 pb-6">
      <Button 
        className="absolute top-2 right-2"
        variant="destructive"
        onClick={leave}
      >
        Leave
      </Button>

      <GameHeader
        time={game.time}
        me={me.username}
        opponent={opponent?.[1] ?? "Opponent"}
        opponentStatus={opponent && game.userIDtoStatus.get(opponent[0])}
        whoseTurn={whoseTurn}
        winner={winner}
        isDraw={game.isDraw}
      />

      <Board
        game={gameState.game}
        requestMove={gameState.move}
      />
    </div>
  )
}
