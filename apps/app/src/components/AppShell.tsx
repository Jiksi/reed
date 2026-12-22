import React, { useState } from "react"
import { Link, useLocation } from "@tanstack/react-router"
import {
  Activity,
  BookOpen,
  Check,
  CheckSquare,
  Globe,
  KeyRound,
  LayoutDashboard,
  LogOut,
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
import { api, type SyncJob, type WAStatus } from "@/lib/api"
import type { TranslationKey } from "@/lib/i18n"
import { LINKS } from "@/lib/links"
import { cn } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { ReedLogo } from "@/components/ReedLogo"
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
  authRequired?: boolean
  onSignedOut?: () => void
  children: React.ReactNode
}

interface NavItem {
  to:
    | "/app"
    | "/app/ui/whitelist"
    | "/app/ui/chats"
    | "/app/ui/mcp"
    | "/app/ui/connectors"
    | "/app/ui/privacy"
    | "/app/ui/audit"
  labelKey: TranslationKey
  icon: React.ComponentType<{ className?: string }>
  end?: boolean
  showSyncBadge?: boolean
}

const workspaceNavItems: NavItem[] = [
  { to: "/app", labelKey: "nav.dashboard", icon: LayoutDashboard, end: true },
  {
    to: "/app/ui/whitelist",
    labelKey: "nav.whitelist",
    icon: CheckSquare,
    showSyncBadge: true,
  },
  { to: "/app/ui/chats", labelKey: "nav.chats", icon: MessageSquareText },
]

const securityNavItems: NavItem[] = [
  { to: "/app/ui/mcp", labelKey: "nav.mcp", icon: KeyRound },
  { to: "/app/ui/connectors", labelKey: "nav.connectors", icon: Plug },
  { to: "/app/ui/privacy", labelKey: "nav.privacy", icon: ShieldCheck },
  { to: "/app/ui/audit", labelKey: "nav.audit", icon: Activity },
]

const allNavItems: NavItem[] = [...workspaceNavItems, ...securityNavItems]

function getWAStatusMeta(
  waStatus: WAStatus,
  t: (key: TranslationKey, vars?: Record<string, string | number>) => string
) {
  switch (waStatus.state) {
    case "connected":
      return {
        label: t("header.waConnected"),
        dotClass: "bg-emerald-500 dark:bg-[#8CF5BE] ring-4 ring-emerald-500/20 dark:ring-[#8CF5BE]/20",
      }
    case "qr_pending":
      return {
        label: t("header.waQrPending"),
        dotClass: "bg-amber-500 ring-4 ring-amber-500/20",
      }
    case "connecting":
      return {
        label: t("header.waConnecting"),
        dotClass: "bg-sky-500 animate-pulse ring-4 ring-sky-500/20",
      }
    case "logged_out":
      return {
        label: t("header.waLoggedOut"),
        dotClass: "bg-destructive ring-4 ring-destructive/20",
      }
    case "error":
      return {
        label: t("header.waError"),
        dotClass: "bg-destructive ring-4 ring-destructive/20",
      }
    default:
      return {
        label: t("header.waDisconnected"),
        dotClass: "bg-muted-foreground/50",
      }
  }
}

function ReedSidebar({
  activeJobsCount,
  waStatus,
}: {
  activeJobsCount: number
  waStatus: WAStatus
}) {
  const { pathname } = useLocation()
  const { setOpenMobile } = useSidebar()
  const { t } = useLanguage()

  const isRouteActive = (item: NavItem) =>
    item.end ? pathname === "/app" || pathname === "/app/" : pathname.startsWith(item.to)

  const statusMeta = getWAStatusMeta(waStatus, t)
  const statusDetail = waStatus.phone
    ? `+${waStatus.phone}${waStatus.push_name ? ` · ${waStatus.push_name}` : ""}`
    : t(`waState.${waStatus.state}` as TranslationKey)
  const statusTooltip = waStatus.phone
    ? `${statusMeta.label} (${statusDetail})`
    : statusMeta.label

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
              <Link to="/app" onClick={() => setOpenMobile(false)}>
                <div className="flex size-8 shrink-0 items-center justify-center">
                  <ReedLogo className="size-8" />
                </div>
                <span className="font-brand text-xl font-semibold tracking-[-0.04em] text-[#103D33] dark:text-[#F5F7F4] truncate group-data-[collapsible=icon]:hidden">
                  reed
                </span>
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
            <SidebarMenuButton size="sm" asChild tooltip="Documentation">
              <a href={LINKS.docs} target="_blank" rel="noreferrer" onClick={() => setOpenMobile(false)}>
                <BookOpen />
                <span>Docs</span>
              </a>
            </SidebarMenuButton>
          </SidebarMenuItem>
          <SidebarMenuItem>
            <SidebarMenuButton
              size="lg"
              asChild
              tooltip={statusTooltip}
              className="h-auto py-2"
            >
              <Link to="/app" onClick={() => setOpenMobile(false)}>
                <div className="flex size-8 items-center justify-center shrink-0">
                  <span className={cn("size-2.5 rounded-full", statusMeta.dotClass)} />
                </div>
                <div className="grid flex-1 text-left text-xs leading-tight group-data-[collapsible=icon]:hidden">
                  <span className="font-medium text-foreground truncate">
                    {statusMeta.label}
                  </span>
                  <span className="text-[11px] text-muted-foreground truncate">
                    {statusDetail}
                  </span>
                </div>
              </Link>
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
  authRequired = false,
  onSignedOut,
  children,
}: AppShellProps) {
  const { pathname } = useLocation()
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

  const currentNav = allNavItems.find((item) =>
    item.end ? pathname === "/app" || pathname === "/app/" : pathname.startsWith(item.to)
  )
  const pageTitle = currentNav ? t(currentNav.labelKey) : "reed"
  const isChatsRoute = pathname.startsWith("/app/ui/chats")

  return (
    <SidebarProvider>
      <ReedSidebar activeJobsCount={activeJobs.length} waStatus={waStatus} />

      <SidebarInset className={cn(isChatsRoute && "h-[100dvh] overflow-hidden")}>
        <header className="sticky top-0 z-30 flex h-12 shrink-0 items-center justify-between gap-2 border-b bg-background/95 px-3 backdrop-blur sm:gap-3 sm:px-4 md:px-6">
          <div className="flex items-center gap-1.5 sm:gap-2.5 min-w-0">
            <SidebarTrigger className="-ml-1 shrink-0" />
            <Separator orientation="vertical" className="h-4 shrink-0" />
            <h1 className="text-sm sm:text-base font-semibold tracking-tight truncate">
              {pageTitle}
            </h1>
          </div>

          <div className="flex items-center gap-1 sm:gap-2 shrink-0">
            {activeJobs.length > 0 && (
              <Link to="/app/ui/whitelist" className="shrink-0">
                <Badge
                  variant="secondary"
                  className="gap-1 text-[11px] sm:text-xs hover:bg-secondary/80"
                >
                  <RefreshCw className="h-3 w-3 animate-spin" />
                  <span className="hidden sm:inline">
                    {t("header.syncing", { count: activeJobs.length })}
                  </span>
                  <span className="sm:hidden">{activeJobs.length}</span>
                </Badge>
              </Link>
            )}

            <Button
              variant={paused ? "default" : "outline"}
              size="sm"
              disabled={togglingPause}
              onClick={handleTogglePause}
              title={paused ? t("header.resumeService") : t("header.pauseKillSwitch")}
              aria-label={paused ? t("header.resumeService") : t("header.pauseKillSwitch")}
              className={cn(
                "h-8 px-2 sm:px-2.5 text-xs",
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

            <DropdownMenu modal={false}>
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

            {authRequired && onSignedOut && (
              <Button
                variant="ghost"
                size="sm"
                className="h-8 px-2 text-xs text-muted-foreground hover:text-foreground"
                onClick={onSignedOut}
                title={t("header.signOut")}
                aria-label={t("header.signOut")}
              >
                <LogOut className="h-4 w-4" />
                <span className="hidden md:inline">{t("header.signOut")}</span>
              </Button>
            )}
          </div>
        </header>

        {paused && (
          <div className="border-b bg-amber-500/15 px-4 py-2 text-xs font-medium text-amber-800 dark:text-amber-200 md:px-6">
            {t("header.pausedBanner")}
          </div>
        )}

        <div
          className={cn(
            isChatsRoute
              ? "flex-1 min-h-0 flex flex-col w-full overflow-hidden p-0 lg:p-3 lg:max-w-7xl lg:mx-auto"
              : "flex-1 p-3 sm:p-4 md:p-5 max-w-7xl w-full mx-auto min-w-0 overflow-x-clip"
          )}
        >
          {children}
        </div>
      </SidebarInset>
    </SidebarProvider>
  )
}
