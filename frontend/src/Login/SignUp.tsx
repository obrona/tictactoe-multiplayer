import type { AuthResult } from "@/hooks/useAuth"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useContext, useState } from "react"
import { toast } from "sonner"
import { AuthContext } from "@/Auth/Auth"
import { Navigate } from "react-router"

interface SignUpProps {
  setState(s: string): void,
  signup(username: string, email: string, password: string): Promise<AuthResult>
}

export function SignUp(prop: SignUpProps) {
  const { setState, signup } = prop

  const auth = useContext(AuthContext)

  const [email, setEmail] = useState<string>("")
  const [username, setUsername] = useState<string>("")
  const [password, setPassword] = useState<string>("")

  const [isSubmitting, setIsSubmitting] = useState<boolean>(false)

  async function onSubmit(event: React.SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (isSubmitting) return

    if (!username.trim() || !email.trim() || !password) {
      toast.error("Enter your email, username and password.")
      return
    }

    setIsSubmitting(true)
    const res = await signup(username.trim(), email.trim(), password)
    setIsSubmitting(false)

    if (!res.success) {
      toast.error(res.error)
      return
    }

    toast.success("Account created successfully!")
  }

  if (auth.user) {
    return <Navigate to="/" replace />
  }


  return (
    <Card className="w-full max-w-sm">
      <CardHeader className="flex items-center justify-between text-left">
        <CardTitle>Create an account</CardTitle>
        <CardAction>
          <Button variant="link" onClick={() => setState("login")}>Login</Button>
        </CardAction>
      </CardHeader>
      <CardContent>
        <form id="signup-form" onSubmit={onSubmit}>
          <div className="flex flex-col gap-6">
             <div className="flex flex-col gap-2">
              <Label htmlFor="email">Email</Label>
              <Input
                id="email"
                type="email"
                required
                value={email}
                onChange={ev => setEmail(ev.target.value)}
              />
            </div>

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
              <Label htmlFor="password">Password</Label>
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
        <Button type="submit" form="signup-form" className="w-full" disabled={isSubmitting}>
          {isSubmitting ? "Signing up..." : "Sign Up"}
        </Button>
      </CardFooter>
    </Card>
  )
}
