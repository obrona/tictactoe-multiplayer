import { TicTacToe } from "@/hooks/tictactoeGame";
import { useGame } from "@/hooks/useGame";
import { createContext } from "react";
import { Idle } from "./Idle";
import { Queuing } from "./Queuing";
import { Playing } from "./Playing";

export const GameContext = createContext<ReturnType<typeof useGame>>({
  state: "idle",
  game: new TicTacToe(() => {}),
  otherPlayerState: "connected",
  requestMatch: () => {},
  move: () => {},
  leave: () => {},
})

export function GamePage() {
  const gameState = useGame()
  const { state } = gameState
  
  return (
    <GameContext value={gameState}>
      {state === "idle" && <Idle requestQueue={gameState.requestMatch} />} 
      {state === "queuing" && <Queuing />}
      {state === "playing" && <Playing />}
    </GameContext>
  )
}
