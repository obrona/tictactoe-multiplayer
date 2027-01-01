import { createContext } from "react";
import { Outlet } from "react-router";
import { useAuth } from "../hooks/useAuth";

export const AuthContext = createContext<ReturnType<typeof useAuth>>({
  loading: false,
  user: null,
  signup: async () => ({ success: false, error: "Auth provider is missing." }),
  login: async () => ({ success: false, error: "Auth provider is missing." }),
  logout: async () => ({ success: false, error: "Auth provider is missing." }),
}) 

export function Auth() {
  const auth = useAuth()

  return (
    <AuthContext value={auth}>
      <Outlet />
    </AuthContext>
  )
}