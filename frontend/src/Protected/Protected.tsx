import { AuthContext } from "@/Auth/Auth";
import { Spinner } from "@/components/ui/spinner";
import { useContext } from "react";
import { Navigate, Outlet } from "react-router";

export function ProtectedRoute() {
  const auth = useContext(AuthContext)

  if (auth.loading) {
    return (
      <div className="min-h-screen w-full flex flex-col items-center justify-center gap-3">
        <Spinner className="size-20" />
        <p>Loading user...</p>
      </div>
    )
  }
  
  if (auth.user === null) return <Navigate to="/login" replace />
  
  return <Outlet />
}
