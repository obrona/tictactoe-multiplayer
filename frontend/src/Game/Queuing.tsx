import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { useContext } from "react";
import { GameContext } from "./GamePage";

export function Queuing() {
  const { leave } = useContext(GameContext)
  return (
    <div className="min-h-screen w-full flex flex-col items-center justify-center relative">
      <Button 
        className="absolute top-2 right-2" 
        variant="destructive"
        onClick={leave}
      >
        Leave
      </Button>
      <Spinner className="size-10" />
      <div className="text-sm opacity-60">Looking for an opponent...</div>
    </div>
  )
}