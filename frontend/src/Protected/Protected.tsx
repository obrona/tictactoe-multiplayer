import { AuthContext } from "@/Auth/Auth";
import { Spinner } from "@/components/ui/spinner";
import { useContext } from "react";
import { Navigate, Outlet } from "react-router";

export function ProtectedRoute() {
  const auth = useContext(AuthContext)

  if (auth.loading) {
    return (
      <div className="min-h-screen w-full flex items-center ">
        <Spinner className="size-40" />
        <p>Loading user...</p>
      </div>
    )
  }
  
  if (auth.user === null) return <Navigate to="/login" replace />
  
  return <Outlet />
}