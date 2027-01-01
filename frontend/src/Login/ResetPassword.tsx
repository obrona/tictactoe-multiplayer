import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useState } from "react";

interface ResetPasswordProps {
  setPage(s: string): void,
}

export function ResetPassword(props: ResetPasswordProps) {
  const { setPage } = props

  const [email, setEmail] = useState<string>("")
  return (
    <Card className="w-full max-w-sm">
      <CardHeader>
        <CardTitle className="self-baseline">Reset password</CardTitle>
        <CardDescription>Enter your email associated with your account</CardDescription>
        <CardAction className="row-span-1 self-baseline">
          <Button 
            variant="link"
            onClick={() => setPage("login")}
          >
            Login
          </Button>
        </CardAction>
      </CardHeader>
      
      <CardContent>
        <form id="reset-password-form">
          <div className="flex flex-col gap-2">
            <Label>Email</Label>
            <Input 
              id="email"
              type="email"
              value={email}
              onChange={ev => setEmail(ev.target.value)}
            />
          </div>
        </form>
      </CardContent>
      <CardFooter>
        <Button className="w-full" type="submit">Reset</Button>
      </CardFooter>
    </Card>
  )
}
