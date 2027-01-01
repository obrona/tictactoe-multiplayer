import { useContext, useState } from "react"
import { AuthContext } from "@/Auth/Auth"
import { ResetPassword } from "./ResetPassword"
import { Login } from "./Login"
import { SignUp } from "./SignUp"

export function LoginPage() {
  const {login, signup} = useContext(AuthContext)

  const [page, setPage] = useState<string>("login")

  return (
    <div className="flex min-h-svh items-center justify-center bg-muted/50 p-4">
      {page === "login" && <Login setPage={setPage} login={login} />}
      {page === "signup" && <SignUp setState={setPage} signup={signup} />}
      {page === "reset password" && <ResetPassword setPage={setPage}/>}
    </div>
  )
}
