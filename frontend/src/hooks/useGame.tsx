import { useState, useRef, useEffect } from "react";
import { TicTacToe, type GameSnapshot } from "./tictactoeGame";
import { toast } from "sonner";
import { useNavigate } from "react-router";

type GameState = "idle" | "queuing" | "playing"

type GameMessage =
  | { type: GameState; data: null }
  | { type: "game broadcast"; data: GameSnapshot }
  | {
      type: "other player connected" | "other player disconnected" | "other player left"
      data: { player: string }
    }

type OtherPlayerState = "connected" | "disconnected" | "left"

export function useGame() {
  const [state, setState] = useState<GameState>("idle")
  const [, setTick] = useState<boolean>(false)
  
  const [game] = useState(() => new TicTacToe(() => setTick(t => !t)))
  const [otherPlayerState, setOtherPlayerState] = useState<OtherPlayerState>("connected");

  const socketRef = useRef<WebSocket | null>(null);

  const navigate = useNavigate()

  useEffect(() => {
    const socket = new WebSocket(
      import.meta.env.DEV
        ? "/api/ws"
        : `${import.meta.env.VITE_BACKEND_URL}/ws`
    )

    socketRef.current = socket

    socket.onmessage = (event: MessageEvent<string>) => {
      const { type, data }: GameMessage = JSON.parse(event.data)

      switch (type) {
        case "idle":
        case "queuing":
          setState(type)
          break

        case "game broadcast":
          setState("playing")
          game.setGameFromSnapshot(data)
          break

        case "other player connected":
          toast(`${data.player} connected`)
          setOtherPlayerState("connected")
          break

        case "other player disconnected":
          toast(`${data.player} disconnected`)
          setOtherPlayerState("disconnected")
          break

        case "other player left":
          toast(`${data.player} left`)
          setOtherPlayerState("left")
      }
    }

    return () => {
      socketRef.current?.close()
      socketRef.current = null
    }
  }, [])

  function emit(type: string, data: unknown) {
    const sock = socketRef.current
    if (sock === null) return
    if (sock.readyState !== WebSocket.OPEN) return
    sock.send(JSON.stringify({ type, data }))
  }

  function requestMatch() {
    if (state !== "idle") return
    emit("request match", null)
  }

  function move(r: number, c: number) {
    if (state !== "playing") return
    emit("move", [r, c])
  }

  function leave() {
    if (state === "idle") return;
    emit("leave", null)
    navigate("/")
  }



  return { 
    state,
    game,
    otherPlayerState,
    requestMatch,
    move,
    leave,
  }
}
 