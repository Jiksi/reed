import React, { useState } from "react"
import { Link, useLocation } from "react-router-dom"
import {
  Activity,
  Check,
  CheckSquare,
  Globe,
  KeyRound,
  LayoutDashboard,
  Lock,
  MessageSquareText,
  Moon,
  Pause,
  Play,
  Plug,
  RefreshCw,
  ShieldCheck,
  Sun,
} from "lucide-react"
import { toast } from "sonner"
import { api, SyncJob, WAStatus } from "@/lib/api"
import { TranslationKey } from "@/lib/i18n"
import { cn } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { useTheme } from "@/components/ThemeProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Separator } from "@/components/ui/separator"
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarInset,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
  SidebarRail,
  SidebarTrigger,
  useSidebar,
} from "@/components/ui/sidebar"

interface AppShellProps {
  waStatus: WAStatus
  paused: boolean
  activeJobs: SyncJob[]
  onPausedChange: (paused: boolean) => void
  children: React.ReactNode
}

interface NavItem {
  to: string
  labelKey: TranslationKey
  icon: React.ComponentType<{ className?: string }>
  end?: boolean
  showSyncBadge?: boolean
}

const workspaceNavItems: NavItem[] = [
  { to: "/", labelKey: "nav.dashboard", icon: LayoutDashboard, end: true },
  {
    to: "/ui/whitelist",
    labelKey: "nav.whitelist",
    icon: CheckSquare,
    showSyncBadge: true,
  },
  { to: "/ui/chats", labelKey: "nav.chats", icon: MessageSquareText },
]

const securityNavItems: NavItem[] = [
  { to: "/ui/mcp", labelKey: "nav.mcp", icon: KeyRound },
  { to: "/ui/connectors", labelKey: "nav.connectors", icon: Plug },
  { to: "/ui/privacy", labelKey: "nav.privacy", icon: ShieldCheck },
  { to: "/ui/audit", labelKey: "nav.audit", icon: Activity },
]

function ReedSidebar({ activeJobsCount }: { activeJobsCount: number }) {
  const { pathname } = useLocation()
  const { setOpenMobile } = useSidebar()
  const { t } = useLanguage()

  const isRouteActive = (item: NavItem) =>
    item.end ? pathname === item.to : pathname.startsWith(item.to)

  const renderMenuItems = (items: NavItem[]) =>
    items.map((item) => {
      const label = t(item.labelKey)
      const active = isRouteActive(item)
      return (
        <SidebarMenuItem key={item.to}>
          <SidebarMenuButton
            asChild
            isActive={active}
            tooltip={label}
            className="data-[active=true]:bg-primary/15 data-[active=true]:text-primary"
          >
            <Link to={item.to} onClick={() => setOpenMobile(false)}>
              <item.icon />
              <span>{label}</span>
            </Link>
          </SidebarMenuButton>
          {item.showSyncBadge && activeJobsCount > 0 && (
            <SidebarMenuBadge className="bg-primary/15 text-primary">
              {activeJobsCount}
            </SidebarMenuBadge>
          )}
        </SidebarMenuItem>
      )
    })

  return (
    <Sidebar collapsible="icon">
      <SidebarHeader className="border-b border-sidebar-border">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" asChild tooltip="reed">
              <Link to="/" onClick={() => setOpenMobile(false)}>
                <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground font-bold shrink-0">
                  r
                </div>
                <div className="grid flex-1 text-left text-sm leading-tight">
                  <span className="truncate font-semibold tracking-tight">reed</span>
                  <span className="truncate text-[11px] text-muted-foreground flex items-center gap-1">
                    <Lock className="h-3 w-3 shrink-0" />
                    {t("nav.subtitle")}
                  </span>
                </div>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>{t("nav.workspaceGroup")}</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>{renderMenuItems(workspaceNavItems)}</SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarGroup>
          <SidebarGroupLabel>{t("nav.securityGroup")}</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>{renderMenuItems(securityNavItems)}</SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter className="border-t border-sidebar-border">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              size="sm"
              tooltip={t("nav.readOnlyTitle")}
              className="cursor-default hover:bg-transparent active:bg-transparent h-auto py-1.5"
            >
              <Lock className="text-primary shrink-0" />
              <div className="grid flex-1 text-left text-xs leading-tight group-data-[collapsible=icon]:hidden">
                <span className="font-medium text-foreground truncate">
                  {t("nav.readOnlyTitle")}
                </span>
                <span className="text-[11px] text-muted-foreground truncate">
                  {t("nav.readOnlyDesc")}
                </span>
              </div>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>

      <SidebarRail />
    </Sidebar>
  )
}

export function AppShell({
  waStatus,
  paused,
  activeJobs,
  onPausedChange,
  children,
}: AppShellProps) {
  const { theme, toggleTheme } = useTheme()
  const { language, setLanguage, t } = useLanguage()
  const [togglingPause, setTogglingPause] = useState(false)

  const handleTogglePause = async () => {
    setTogglingPause(true)
    try {
      const res = paused ? await api.resume() : await api.pause()
      onPausedChange(res.paused)
      toast.success(res.paused ? t("header.pausedToast") : t("header.resumedToast"))
    } catch (err: any) {
      toast.error(err.message || t("header.pauseErrorToast"))
    } finally {
      setTogglingPause(false)
    }
  }

  const waBadge = () => {
    const cls = "whitespace-nowrap shrink-0 text-[11px] sm:text-xs"
    switch (waStatus.state) {
      case "connected":
        return <Badge variant="success" className={cls}>{t("header.waConnected")}</Badge>
      case "qr_pending":
        return <Badge variant="warning" className={cls}>{t("header.waQrPending")}</Badge>
      case "connecting":
        return <Badge variant="secondary" className={cls}>{t("header.waConnecting")}</Badge>
      case "logged_out":
        return <Badge variant="destructive" className={cls}>{t("header.waLoggedOut")}</Badge>
      case "error":
        return <Badge variant="destructive" className={cls}>{t("header.waError")}</Badge>
      default:
        return <Badge variant="outline" className={cls}>{t("header.waDisconnected")}</Badge>
    }
  }

  return (
    <SidebarProvider>
      <ReedSidebar activeJobsCount={activeJobs.length} />

      <SidebarInset>
        <header className="sticky top-0 z-30 flex h-14 shrink-0 items-center justify-between gap-2 border-b bg-background/95 px-3 backdrop-blur sm:gap-3 sm:px-4 md:px-6">
          <div className="flex items-center gap-1.5 sm:gap-2.5 min-w-0">
            <SidebarTrigger className="-ml-1 shrink-0" />
            <Separator orientation="vertical" className="h-4 shrink-0" />
            {waBadge()}
            {waStatus.phone && (
              <span className="hidden text-xs text-muted-foreground md:inline truncate">
                +{waStatus.phone} {waStatus.push_name ? `(${waStatus.push_name})` : ""}
              </span>
            )}
            {activeJobs.length > 0 && (
              <Badge variant="secondary" className="gap-1 shrink-0 text-[11px] sm:text-xs">
                <RefreshCw className="h-3 w-3 animate-spin" />
                <span className="hidden sm:inline">{t("header.syncing", { count: activeJobs.length })}</span>
                <span className="sm:hidden">{activeJobs.length}</span>
              </Badge>
            )}
          </div>

          <div className="flex items-center gap-1 sm:gap-2 shrink-0">
            <Button
              variant={paused ? "default" : "outline"}
              size="sm"
              disabled={togglingPause}
              onClick={handleTogglePause}
              title={paused ? t("header.resumeService") : t("header.pauseKillSwitch")}
              aria-label={paused ? t("header.resumeService") : t("header.pauseKillSwitch")}
              className={cn(
                "px-2 sm:px-3",
                !paused &&
                  "border-amber-500/40 text-amber-600 dark:text-amber-400 hover:bg-amber-500/10"
              )}
            >
              {paused ? (
                <>
                  <Play className="h-3.5 w-3.5" />
                  <span className="hidden sm:inline">{t("header.resumeService")}</span>
                </>
              ) : (
                <>
                  <Pause className="h-3.5 w-3.5" />
                  <span className="hidden sm:inline">{t("header.pauseKillSwitch")}</span>
                </>
              )}
            </Button>

            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-8 gap-1.5 px-2 text-xs font-medium"
                  title={t("nav.switchLanguage")}
                >
                  <Globe className="h-4 w-4" />
                  <span className="uppercase">{language}</span>
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem
                  onClick={() => setLanguage("id")}
                  className="justify-between gap-4"
                >
                  <span>{t("nav.langIndonesian")}</span>
                  {language === "id" && <Check className="h-3.5 w-3.5 text-primary" />}
                </DropdownMenuItem>
                <DropdownMenuItem
                  onClick={() => setLanguage("en")}
                  className="justify-between gap-4"
                >
                  <span>{t("nav.langEnglish")}</span>
                  {language === "en" && <Check className="h-3.5 w-3.5 text-primary" />}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>

            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8"
              onClick={toggleTheme}
              title={t("nav.toggleTheme")}
            >
              {theme === "dark" ? (
                <Sun className="h-4 w-4" />
              ) : (
                <Moon className="h-4 w-4" />
              )}
            </Button>
          </div>
        </header>

        {paused && (
          <div className="border-b bg-amber-500/15 px-4 py-2 text-xs font-medium text-amber-800 dark:text-amber-200 md:px-6">
            {t("header.pausedBanner")}
          </div>
        )}

        <div className="flex-1 p-3 sm:p-4 md:p-6 max-w-7xl w-full mx-auto min-w-0">{children}</div>
      </SidebarInset>
    </SidebarProvider>
  )
}
