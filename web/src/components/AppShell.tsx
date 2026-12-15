import React, { useState } from "react"
import { NavLink } from "react-router-dom"
import {
  LayoutDashboard,
  CheckSquare,
  MessageSquareText,
  KeyRound,
  ShieldCheck,
  Activity,
  Pause,
  Play,
  Sun,
  Moon,
  RefreshCw,
  Menu,
  X,
  Lock,
} from "lucide-react"
import { toast } from "sonner"
import { api, SyncJob, WAStatus } from "@/lib/api"
import { cn } from "@/lib/utils"
import { useTheme } from "@/components/ThemeProvider"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"

interface AppShellProps {
  waStatus: WAStatus
  paused: boolean
  activeJobs: SyncJob[]
  onPausedChange: (paused: boolean) => void
  children: React.ReactNode
}

const navItems = [
  { to: "/", label: "Dashboard", icon: LayoutDashboard, end: true },
  { to: "/ui/whitelist", label: "Whitelist & Sync", icon: CheckSquare },
  { to: "/ui/chats", label: "Chat Explorer", icon: MessageSquareText },
  { to: "/ui/mcp", label: "MCP & Tokens", icon: KeyRound },
  { to: "/ui/privacy", label: "Privacy & Redaction", icon: ShieldCheck },
  { to: "/ui/audit", label: "Audit Log", icon: Activity },
]

export function AppShell({
  waStatus,
  paused,
  activeJobs,
  onPausedChange,
  children,
}: AppShellProps) {
  const { theme, toggleTheme } = useTheme()
  const [togglingPause, setTogglingPause] = useState(false)
  const [mobileOpen, setMobileOpen] = useState(false)

  const handleTogglePause = async () => {
    setTogglingPause(true)
    try {
      const res = paused ? await api.resume() : await api.pause()
      onPausedChange(res.paused)
      toast.success(res.paused ? "Service paused (AI & ingestion stopped)" : "Service resumed")
    } catch (err: any) {
      toast.error(err.message || "Gagal mengubah status pause")
    } finally {
      setTogglingPause(false)
    }
  }

  const waBadge = () => {
    switch (waStatus.state) {
      case "connected":
        return <Badge variant="success">WA Connected</Badge>
      case "qr_pending":
        return <Badge variant="warning">Scan QR Needed</Badge>
      case "connecting":
        return <Badge variant="secondary">Connecting…</Badge>
      case "logged_out":
        return <Badge variant="destructive">Logged Out</Badge>
      case "error":
        return <Badge variant="destructive">WA Error</Badge>
      default:
        return <Badge variant="outline">Disconnected</Badge>
    }
  }

  const sidebarContent = (
    <div className="flex h-full flex-col">
      <div className="flex items-center gap-2.5 px-5 py-4 border-b">
        <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-primary-foreground font-bold">
          r
        </div>
        <div className="flex flex-col">
          <span className="font-semibold tracking-tight leading-none">reed</span>
          <span className="text-[11px] text-muted-foreground mt-1 flex items-center gap-1">
            <Lock className="h-3 w-3" /> Read-Only WA MCP
          </span>
        </div>
      </div>
      <nav className="flex-1 space-y-1 p-3">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.end}
            onClick={() => setMobileOpen(false)}
            className={({ isActive }) =>
              cn(
                "flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                isActive
                  ? "bg-primary/15 text-primary"
                  : "text-muted-foreground hover:bg-accent hover:text-foreground"
              )
            }
          >
            <item.icon className="h-4 w-4" />
            {item.label}
          </NavLink>
        ))}
      </nav>
      <div className="border-t p-4 text-xs text-muted-foreground space-y-1">
        <div className="font-medium text-foreground">Mode: Strictly Read-Only</div>
        <div>Loopback 127.0.0.1 only · No send/reply code</div>
      </div>
    </div>
  )

  return (
    <div className="flex min-h-screen bg-background">
      {/* Desktop sidebar */}
      <aside className="hidden w-60 shrink-0 border-r bg-card md:block">{sidebarContent}</aside>

      {/* Mobile drawer */}
      {mobileOpen && (
        <div className="fixed inset-0 z-50 flex md:hidden">
          <div className="fixed inset-0 bg-black/60" onClick={() => setMobileOpen(false)} />
          <aside className="relative z-10 w-64 bg-card border-r h-full">
            <button
              onClick={() => setMobileOpen(false)}
              className="absolute right-3 top-4 p-1 text-muted-foreground"
            >
              <X className="h-4 w-4" />
            </button>
            {sidebarContent}
          </aside>
        </div>
      )}

      <div className="flex flex-1 flex-col min-w-0">
        <header className="sticky top-0 z-30 flex h-14 items-center justify-between gap-3 border-b bg-background/95 px-4 backdrop-blur md:px-6">
          <div className="flex items-center gap-2.5">
            <Button
              variant="ghost"
              size="icon"
              className="md:hidden"
              onClick={() => setMobileOpen(true)}
            >
              <Menu className="h-5 w-5" />
            </Button>
            {waBadge()}
            {waStatus.phone && (
              <span className="hidden text-xs text-muted-foreground sm:inline">
                +{waStatus.phone} {waStatus.push_name ? `(${waStatus.push_name})` : ""}
              </span>
            )}
            {activeJobs.length > 0 && (
              <Badge variant="secondary" className="gap-1">
                <RefreshCw className="h-3 w-3 animate-spin" />
                Syncing ({activeJobs.length})
              </Badge>
            )}
          </div>

          <div className="flex items-center gap-2">
            <Button
              variant={paused ? "default" : "outline"}
              size="sm"
              disabled={togglingPause}
              onClick={handleTogglePause}
              className={cn(
                !paused && "border-amber-500/40 text-amber-600 dark:text-amber-400 hover:bg-amber-500/10"
              )}
            >
              {paused ? (
                <>
                  <Play className="h-3.5 w-3.5" /> Resume Service
                </>
              ) : (
                <>
                  <Pause className="h-3.5 w-3.5" /> Pause Kill-Switch
                </>
              )}
            </Button>
            <Button variant="ghost" size="icon" onClick={toggleTheme} title="Toggle theme">
              {theme === "dark" ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </Button>
          </div>
        </header>

        {paused && (
          <div className="border-b bg-amber-500/15 px-4 py-2 text-xs font-medium text-amber-800 dark:text-amber-200 md:px-6">
            Service sedang dalam mode PAUSE — ingestion pesan baru dan seluruh endpoint AI/MCP dinonaktifkan (HTTP 503).
          </div>
        )}

        <main className="flex-1 p-4 md:p-6 max-w-7xl w-full mx-auto">{children}</main>
      </div>
    </div>
  )
}
