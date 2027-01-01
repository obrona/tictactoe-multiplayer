import type { AuthResult } from "@/hooks/useAuth"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useContext, useState } from "react"
import { toast } from "sonner"
import { AuthContext } from "@/Auth/Auth"
import { Navigate } from "react-router"

interface LoginProps {
  setPage(s: string): void,
  login(username: string, password: string): Promise<AuthResult>
}

export function Login(props: LoginProps) {
  const { setPage, login } = props

  const auth = useContext(AuthContext)

  const [username, setUsername] = useState<string>("")
  const [password, setPassword] = useState<string>("")

  const [isSubmitting, setIsSubmitting] = useState<boolean>(false)

  async function onSubmit(event: React.SubmitEvent<HTMLFormElement>) {
    event.preventDefault()

    if (username.length === 0 || password.length === 0) {
      toast.error("Username or password is empty!")
      return
    }

    setIsSubmitting(true)
    const res = await login(username, password)
    setIsSubmitting(false)
    
    if (!res.success) {
      toast.error(res.error)
    }
  }

  if (auth.user) {
    return <Navigate to="/" replace />
  }

  return (
    <Card className="w-full max-w-sm">
      <CardHeader className="flex items-center justify-between text-left">
        <CardTitle>Login to your account</CardTitle>
        <CardAction>
          <Button variant="link" onClick={() => setPage("signup")}>Sign Up</Button>
        </CardAction>
      </CardHeader>
      <CardContent>
         <form id="login-form" onSubmit={onSubmit}>
          <div className="flex flex-col gap-6">
            <div className="flex flex-col gap-2">
              <Label htmlFor="username">Username</Label>
              <Input
                id="username"
                type="text"
                required
                value={username}
                onChange={ev => setUsername(ev.target.value)}
              />
            </div>

            <div className="flex flex-col gap-2">
              <div className="flex items-center justify-between">
                <Label htmlFor="password">Password</Label>
                <Button 
                    variant="link" 
                    onClick={() => setPage("reset password")}
                >
                    Forgot your password?
                </Button>
              </div>
              <Input
                id="password"
                type="password"
                required
                value={password}
                onChange={ev => setPassword(ev.target.value)}
              />
            </div>
          </div>
        </form>
      </CardContent>
      <CardFooter>
        <Button 
          type="submit" 
          className="w-full" 
          form="login-form"
          disabled={isSubmitting}>
            {isSubmitting ? "Logging in" : "Login"}
        </Button>
      </CardFooter>
    </Card>
  )
}
