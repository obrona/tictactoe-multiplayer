import { Spinner } from "@/components/ui/spinner";

export function Queuing() {
  return (
    <div className="min-h-screen w-full flex flex-col items-center justify-center">
      <Spinner className="size-40" />
      <div>Looking for an opponent</div>
    </div>
  )
}