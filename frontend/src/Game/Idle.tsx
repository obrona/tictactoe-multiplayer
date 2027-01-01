import { Button } from "@/components/ui/button";

interface IdleProps {
  requestQueue(): void
}

export function Idle(props: IdleProps) {
  const { requestQueue } = props

  return (
    <div className="min-h-screen w-full flex flex-col items-center justify-center">
      <Button onClick={requestQueue}>Queue</Button>
    </div>
  )
}