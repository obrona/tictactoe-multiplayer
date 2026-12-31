import { useState } from "react";

interface User {
    user_id: number,
    username: string,
    email: string,
}

export function useAuth() {
    const [loading, setLoading] = useState<boolean>(false)
    const [user, setUser] = useState<User | null>(null);

}