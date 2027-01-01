import axios from "axios"
import { useEffect, useRef, useState } from "react"
import { api } from "./api"

interface User {
  user_id: number
  username: string
  email: string
}

export type AuthResult =
  | { success: true }
  | { success: false; error: string }

function getAuthError(err: unknown): string {
  if (axios.isAxiosError(err)) {
    if (!err.response) {
      return "Unable to connect to the server. Please try again."
    }

    const { status, data } = err.response
    if (status === 400 && typeof data === "string" && data.trim()) {
      return data.trim()
    }
  }

  return "Something went wrong. Please try again."
}

export function useAuth() {
  const [loading, setLoading] = useState(true)
  const [user, setUser] = useState<User | null>(null)
  const sessionCheck = useRef<AbortController | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    sessionCheck.current = controller
    const { signal } = controller

    api.get<User>("/auth/me", { signal })
      .then(({ data }) => {
        if (!signal.aborted) setUser(data)
      })
      .catch(() => {
        if (!signal.aborted) setUser(null)
      })
      .finally(() => {
        if (!signal.aborted) setLoading(false)
      })

    return () => controller.abort()
  }, [])

  async function signup(username: string, email: string, password: string): Promise<AuthResult> {
    try {
      const { data } = await api.post<User>(
        "/auth/signup",
        { username, email, password },
      )

      // A late session check could overwrite the newly authenticated user.
      sessionCheck.current?.abort()
      setUser(data)
      setLoading(false)
      return { success: true }
    } catch (err) {
      return { success: false, error: getAuthError(err) }
    }
  }

  async function login(username: string, password: string): Promise<AuthResult> {
    try {
      const { data } = await api.post<User>(
        "/auth/login",
        { username, password },
      )

      sessionCheck.current?.abort()
      setUser(data)
      setLoading(false)
      return { success: true }
    } catch (err) {
      return { success: false, error: getAuthError(err) }
    }
  }

  async function logout(): Promise<AuthResult> {
    try {
      await api.post("/auth/logout")
      setUser(null)
      return { success: true }
    } catch (err) {
      return { success: false, error: getAuthError(err) }
    }
  }

  return { loading, user, signup, login, logout }
}
