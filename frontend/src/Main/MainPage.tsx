import { AuthContext } from "@/Auth/Auth"
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu"
import { Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarHeader, SidebarInset, SidebarMenu, SidebarMenuButton, SidebarMenuItem, SidebarProvider, SidebarTrigger } from "@/components/ui/sidebar"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { LayoutDashboard, Swords, TicTacToe } from "lucide-react"
import { useContext } from "react"
import { Outlet, useLocation, useNavigate } from "react-router"
import { toast } from "sonner"

function AppSidebar() {
  const { user, logout } = useContext(AuthContext)

  const { pathname } = useLocation()
  const navigate = useNavigate()

  return (
    <Sidebar collapsible="icon">
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              size="lg"
              className="group-data-[collapsible=icon]:justify-center [&>svg]:size-6"
            >
              <TicTacToe />
              <span className="group-data-[collapsible=icon]:hidden text-lg">Tic Tac Toe</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton 
                tooltip="Dashboard"
                isActive={pathname === "/"}
                onClick={() => navigate("/")}
              >
                <LayoutDashboard />
                <span className="group-data-[collapsible=icon]:hidden">Dashboard</span>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>

        <SidebarGroup>
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton 
                tooltip="Play"
                isActive={pathname === "/play"}
                onClick={() => navigate("/play")}
              >
                <Swords />
                <span className="group-data-[collapsible=icon]:hidden">Play</span>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <DropdownMenu>
              <DropdownMenuTrigger
                render={<SidebarMenuButton size="lg" />}
              >
                <Avatar>
                  <AvatarImage alt={user?.username} />
                  <AvatarFallback className="rounded-lg">
                    {user?.username.slice(0, 2).toUpperCase()}
                  </AvatarFallback>
                </Avatar>
                <div className="grid">
                  <div className="font-medium">{user?.username}</div>
                  <div className="text-xs ">{user?.email}</div>
                </div>
              </DropdownMenuTrigger>
              <DropdownMenuContent className="w-20" side="right">
                <DropdownMenuItem 
                  variant="destructive"
                  onClick={async () => {
                    const res = await logout()
                    if (!res.success) toast.error(res.error)
                  }}
                >
                    Logout
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
    </Sidebar>
  )
}


export function MainPage() {
  return (
    <SidebarProvider>
      <AppSidebar />
      <SidebarInset className="relative">
        <SidebarTrigger className="absolute top-1 left-1 z-10" />
        <Outlet />
      </SidebarInset>
    </SidebarProvider>
  )
}
