import React, { useEffect, useState } from "react"
import { Link, useLocation } from "@tanstack/react-router"
import {
  Activity,
  BookOpen,
  Check,
  CheckSquare,
  ChevronsUpDown,
  Globe,
  KeyRound,
  Languages,
  Layers,
  LayoutDashboard,
  LogOut,
  MessageSquarePlus,
  MessageSquareText,
  Moon,
  Pause,
  Play,
  Plug,
  Plus,
  RefreshCw,
  Search,
  Settings,
  ShieldCheck,
  Smartphone,
  Sun,
  X,
} from "lucide-react"
import { toast } from "sonner"
import { api, type AccountWithStatus, type SyncJob, type WAStatus } from "@/lib/api"
import { getGroupColorStyle } from "@/lib/groups"
import type { TranslationKey } from "@/lib/i18n"
import { LINKS } from "@/lib/links"
import { cn } from "@/lib/utils"
import { AddAccountDialog } from "@/components/AddAccountDialog"
import { GlobalSearchDialog } from "@/components/GlobalSearchDialog"
import { useLanguage } from "@/components/LanguageProvider"
import { ReedLogo } from "@/components/ReedLogo"
import { useTheme } from "@/components/ThemeProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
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
  accounts: AccountWithStatus[]
  selectedAccountId: string
  onSelectedAccountChange: (accountId: string) => void
  addAccountOpen: boolean
  onAddAccountOpenChange: (open: boolean) => void
  onAccountCreated: (account: AccountWithStatus) => void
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
        dotClass: "bg-success ring-4 ring-success/20",
      }
    case "qr_pending":
      return {
        label: t("header.waQrPending"),
        dotClass: "bg-warning ring-4 ring-warning/20",
      }
    case "connecting":
      return {
        label: t("header.waConnecting"),
        dotClass: "bg-info animate-pulse ring-4 ring-info/20",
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
  accounts,
  selectedAccountId,
  onSelectedAccountChange,
  onAddAccountOpenChange,
  paused,
  togglingPause,
  onTogglePause,
  authRequired,
  onSignedOut,
}: {
  activeJobsCount: number
  waStatus: WAStatus
  accounts: AccountWithStatus[]
  selectedAccountId: string
  onSelectedAccountChange: (accountId: string) => void
  onAddAccountOpenChange: (open: boolean) => void
  paused: boolean
  togglingPause: boolean
  onTogglePause: () => void
  authRequired: boolean
  onSignedOut?: () => void
}) {
  const { pathname } = useLocation()
  const { isMobile, setOpenMobile } = useSidebar()
  const { t } = useLanguage()

  const isRouteActive = (item: NavItem) =>
    item.end ? pathname === "/app" || pathname === "/app/" : pathname.startsWith(item.to)

  const selectedAccount =
    selectedAccountId !== "all" ? accounts.find((a) => a.id === selectedAccountId) : undefined
  const onlineCount = accounts.filter((a) => a.status?.state === "connected").length
  const multiAccountSummary = accounts.length > 1 && !selectedAccount

  const statusMeta = multiAccountSummary
    ? {
        label: t("accounts.onlineSummary", { online: onlineCount, total: accounts.length }),
        dotClass:
          onlineCount === accounts.length
            ? "bg-success ring-4 ring-success/20"
            : onlineCount > 0
            ? "bg-warning ring-4 ring-warning/20"
            : "bg-muted-foreground/50",
      }
    : getWAStatusMeta(selectedAccount?.status ?? waStatus, t)

  const effectiveStatus = selectedAccount?.status ?? waStatus
  const statusDetail = multiAccountSummary
    ? t("accounts.allAccountsLabel")
    : effectiveStatus.phone
    ? `+${effectiveStatus.phone}${effectiveStatus.push_name ? ` · ${effectiveStatus.push_name}` : ""}`
    : t(`waState.${effectiveStatus.state}` as TranslationKey)
  const statusTooltip = multiAccountSummary
    ? `${statusMeta.label} (${accounts.map((a) => a.name).join(", ")})`
    : effectiveStatus.phone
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
                <span className="font-brand text-xl font-bold tracking-[-0.04em] text-foreground truncate group-data-[collapsible=icon]:hidden">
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

        <SidebarGroup className="mt-auto pb-1">
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton size="sm" asChild tooltip={t("nav.docs")}>
                  <a href={LINKS.docs} target="_blank" rel="noreferrer" onClick={() => setOpenMobile(false)}>
                    <BookOpen />
                    <span>{t("nav.docs")}</span>
                  </a>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton size="sm" asChild tooltip={t("nav.websiteTooltip")}>
                  <a href={LINKS.website} target="_blank" rel="noreferrer" onClick={() => setOpenMobile(false)}>
                    <Globe />
                    <span>{t("nav.website")}</span>
                  </a>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton size="sm" asChild tooltip={t("nav.feedbackTooltip")}>
                  <a href={LINKS.githubIssues} target="_blank" rel="noreferrer" onClick={() => setOpenMobile(false)}>
                    <MessageSquarePlus />
                    <span>{t("nav.feedback")}</span>
                  </a>
                </SidebarMenuButton>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter className="border-t border-sidebar-border">
        <SidebarMenu>
          <SidebarMenuItem>
            <DropdownMenu modal={false}>
              <DropdownMenuTrigger asChild>
                <SidebarMenuButton
                  size="lg"
                  tooltip={statusTooltip}
                  className="h-auto py-2 data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
                >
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
                  <ChevronsUpDown className="ml-auto size-4 shrink-0 text-muted-foreground group-data-[collapsible=icon]:hidden" />
                </SidebarMenuButton>
              </DropdownMenuTrigger>
              <DropdownMenuContent
                side={isMobile ? "top" : "right"}
                align="end"
                sideOffset={4}
                className="w-64 rounded-lg"
              >
                <div className="px-2 py-1.5 text-xs text-muted-foreground font-medium">
                  {t("accounts.switcherTitle")}
                </div>
                <DropdownMenuItem
                  onClick={() => onSelectedAccountChange("all")}
                  className="justify-between gap-2"
                >
                  <div className="flex items-center gap-2 min-w-0">
                    <Layers className="h-3.5 w-3.5 text-muted-foreground shrink-0" />
                    <div className="min-w-0">
                      <div className="text-xs font-medium truncate">{t("accounts.allAccountsLabel")}</div>
                      <div className="text-[11px] text-muted-foreground truncate">
                        {t("accounts.onlineSummary", { online: onlineCount, total: Math.max(accounts.length, 1) })}
                      </div>
                    </div>
                  </div>
                  {selectedAccountId === "all" && <Check className="h-3.5 w-3.5 text-primary shrink-0" />}
                </DropdownMenuItem>

                {accounts.length > 0 && <DropdownMenuSeparator />}

                {accounts.map((acc) => {
                  const colorStyle = getGroupColorStyle(acc.color)
                  const st = acc.status
                  const dotClass =
                    st?.state === "connected"
                      ? "bg-success"
                      : st?.state === "qr_pending"
                      ? "bg-warning"
                      : st?.state === "connecting"
                      ? "bg-info animate-pulse"
                      : st?.state === "error" || st?.state === "logged_out"
                      ? "bg-destructive"
                      : "bg-muted-foreground/40"
                  return (
                    <DropdownMenuItem
                      key={acc.id}
                      onClick={() => onSelectedAccountChange(acc.id)}
                      className="justify-between gap-2"
                    >
                      <div className="flex items-center gap-2 min-w-0">
                        <span className={cn("h-2.5 w-2.5 rounded-full shrink-0", colorStyle.dot)} />
                        <div className="min-w-0">
                          <div className="flex items-center gap-1.5 text-xs font-medium truncate">
                            <span className="truncate">{acc.name}</span>
                            {acc.paused && (
                              <Badge variant="warning" className="h-4 px-1 text-[10px]">
                                {t("accounts.pausedBadge")}
                              </Badge>
                            )}
                          </div>
                          <div className="flex items-center gap-1.5 text-[11px] text-muted-foreground truncate">
                            <span className={cn("h-1.5 w-1.5 rounded-full shrink-0", dotClass)} />
                            <span className="truncate">
                              {st?.phone || acc.phone
                                ? `+${st?.phone || acc.phone}`
                                : t(`waState.${st?.state ?? "disconnected"}` as TranslationKey)}
                            </span>
                          </div>
                        </div>
                      </div>
                      {selectedAccountId === acc.id && (
                        <Check className="h-3.5 w-3.5 text-primary shrink-0" />
                      )}
                    </DropdownMenuItem>
                  )
                })}

                <DropdownMenuSeparator />
                <DropdownMenuItem
                  onClick={() => {
                    setOpenMobile(false)
                    onAddAccountOpenChange(true)
                  }}
                  className="gap-2 text-primary focus:text-primary"
                >
                  <Plus className="h-3.5 w-3.5" />
                  <span className="text-xs font-medium">{t("accounts.addAccountButton")}</span>
                </DropdownMenuItem>

                <DropdownMenuSeparator />
                <DropdownMenuItem asChild>
                  <Link to="/app" onClick={() => setOpenMobile(false)} className="gap-2">
                    <Settings className="h-3.5 w-3.5 text-muted-foreground" />
                    <span className="text-xs font-medium">{t("header.accountSettings")}</span>
                  </Link>
                </DropdownMenuItem>
                <DropdownMenuItem
                  disabled={togglingPause}
                  onClick={onTogglePause}
                  className={cn(
                    "gap-2",
                    paused
                      ? "text-amber-700 dark:text-amber-300 font-medium focus:text-amber-800 dark:focus:text-amber-200"
                      : "text-amber-600 dark:text-amber-400 focus:text-amber-700 dark:focus:text-amber-300"
                  )}
                >
                  {paused ? <Play className="h-3.5 w-3.5 shrink-0" /> : <Pause className="h-3.5 w-3.5 shrink-0" />}
                  <span className="text-xs font-medium">
                    {paused ? t("header.resumeService") : t("header.pauseKillSwitch")}
                  </span>
                </DropdownMenuItem>

                {authRequired && onSignedOut && (
                  <>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem
                      onClick={() => {
                        setOpenMobile(false)
                        onSignedOut()
                      }}
                      className="gap-2 text-muted-foreground focus:text-foreground"
                    >
                      <LogOut className="h-3.5 w-3.5" />
                      <span className="text-xs font-medium">{t("header.signOut")}</span>
                    </DropdownMenuItem>
                  </>
                )}
              </DropdownMenuContent>
            </DropdownMenu>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>

      <SidebarRail />
    </Sidebar>
  )
}

export function AppShell({
  waStatus,
  accounts,
  selectedAccountId,
  onSelectedAccountChange,
  addAccountOpen,
  onAddAccountOpenChange,
  onAccountCreated,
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
  const [searchOpen, setSearchOpen] = useState(false)
  const [isMac, setIsMac] = useState(false)

  useEffect(() => {
    setIsMac(typeof navigator !== "undefined" && /Mac|iPhone|iPad|iPod/i.test(navigator.platform))
  }, [])

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault()
        setSearchOpen((prev) => !prev)
      }
    }
    window.addEventListener("keydown", handleKeyDown)
    return () => window.removeEventListener("keydown", handleKeyDown)
  }, [])

  const selectedAccount =
    selectedAccountId !== "all" ? accounts.find((a) => a.id === selectedAccountId) : undefined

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

  useEffect(() => {
    if (!isChatsRoute) return
    const root = document.documentElement
    root.setAttribute("data-viewport-lock", "true")
    window.scrollTo({ top: 0, left: 0, behavior: "instant" })
    return () => {
      root.removeAttribute("data-viewport-lock")
    }
  }, [isChatsRoute])

  return (
    <SidebarProvider
      data-viewport-lock={isChatsRoute ? "true" : undefined}
      className={cn(isChatsRoute && "h-dvh overflow-hidden")}
    >
      <ReedSidebar
        activeJobsCount={activeJobs.length}
        waStatus={waStatus}
        accounts={accounts}
        selectedAccountId={selectedAccountId}
        onSelectedAccountChange={onSelectedAccountChange}
        onAddAccountOpenChange={onAddAccountOpenChange}
        paused={paused}
        togglingPause={togglingPause}
        onTogglePause={handleTogglePause}
        authRequired={authRequired}
        onSignedOut={onSignedOut}
      />

      <SidebarInset className={cn(isChatsRoute && "h-dvh overflow-hidden")}>
        <header className="sticky top-0 z-30 flex h-14 shrink-0 items-center justify-between gap-2 border-b border-border bg-background/95 px-4 backdrop-blur sm:gap-3 sm:px-6">
          <div className="flex items-center gap-2 sm:gap-2.5 min-w-0">
            <SidebarTrigger className="-ml-1.5 h-8 w-8 shrink-0" />
            <Separator orientation="vertical" className="h-4 shrink-0" />
            <h1 className="font-brand text-sm sm:text-base font-semibold tracking-tight truncate">
              {pageTitle}
            </h1>
            {accounts.length > 1 && selectedAccount && (
              <span
                className={cn(
                  "inline-flex items-center gap-1.5 rounded-full border pl-2 pr-1 py-0.5 text-xs font-medium leading-none shrink-0",
                  getGroupColorStyle(selectedAccount.color).pill
                )}
              >
                <span
                  className={cn(
                    "h-1.5 w-1.5 rounded-full shrink-0",
                    getGroupColorStyle(selectedAccount.color).dot
                  )}
                />
                <span className="max-w-[120px] truncate">{selectedAccount.name}</span>
                <button
                  type="button"
                  onClick={() => onSelectedAccountChange("all")}
                  title={t("accounts.clearFilter")}
                  aria-label={t("accounts.clearFilter")}
                  className="inline-flex h-4 w-4 items-center justify-center rounded-full transition-colors hover:bg-black/10 dark:hover:bg-white/15 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60"
                >
                  <X className="h-3 w-3" />
                </button>
              </span>
            )}
          </div>

          <div className="flex items-center gap-1.5 sm:gap-2 shrink-0">
            <Button
              variant="outline"
              size="sm"
              onClick={() => setSearchOpen(true)}
              className="hidden sm:flex h-8 w-44 lg:w-64 justify-between px-2.5 text-xs font-normal text-muted-foreground hover:text-foreground"
              aria-label={t("search.triggerPlaceholder")}
            >
              <span className="flex items-center gap-2 truncate">
                <Search className="h-3.5 w-3.5 shrink-0" />
                <span className="truncate">{t("search.triggerPlaceholder")}</span>
              </span>
              <kbd className="pointer-events-none ml-2 inline-flex h-5 select-none items-center gap-0.5 rounded-sm border border-border bg-surface-subtle px-1.5 font-mono text-[10px] font-medium text-muted-foreground shrink-0">
                {isMac ? "⌘K" : "Ctrl K"}
              </kbd>
            </Button>

            <Button
              variant="ghost"
              size="icon-sm"
              onClick={() => setSearchOpen(true)}
              className="sm:hidden"
              title={t("search.triggerPlaceholder")}
              aria-label={t("search.triggerPlaceholder")}
            >
              <Search className="h-4 w-4" />
            </Button>

            {activeJobs.length > 0 && (
              <Link to="/app/ui/whitelist" className="shrink-0">
                <Badge
                  variant="secondary"
                  className="h-7 gap-1.5 px-2 text-xs tabular-nums hover:bg-secondary/80"
                >
                  <RefreshCw className="h-3.5 w-3.5 animate-spin" />
                  <span className="hidden sm:inline">
                    {t("header.syncing", { count: activeJobs.length })}
                  </span>
                  <span className="sm:hidden">{activeJobs.length}</span>
                </Badge>
              </Link>
            )}

            <DropdownMenu modal={false}>
              <DropdownMenuTrigger asChild>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-8 gap-1.5 px-2 text-xs font-medium"
                  title={t("nav.switchLanguage")}
                  aria-label={t("nav.switchLanguage")}
                >
                  <Languages className="h-4 w-4" />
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
              size="icon-sm"
              onClick={toggleTheme}
              title={t("nav.toggleTheme")}
              aria-label={t("nav.toggleTheme")}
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
          <div className="shrink-0 border-b border-warning-border bg-warning-subtle px-4 py-2.5 text-xs font-medium text-warning-foreground sm:px-6">
            {t("header.pausedBanner")}
          </div>
        )}
        {!paused && selectedAccount?.paused && (
          <div className="flex shrink-0 items-center gap-2 border-b border-warning-border bg-warning-subtle px-4 py-2.5 text-xs font-medium text-warning-foreground sm:px-6">
            <Smartphone className="h-3.5 w-3.5 shrink-0" />
            <span>{t("accounts.accountPausedBanner", { name: selectedAccount.name })}</span>
          </div>
        )}

        <div
          className={cn(
            isChatsRoute
              ? "flex-1 min-h-0 flex flex-col w-full overflow-hidden p-0 lg:p-4 lg:max-w-7xl lg:mx-auto"
              : "flex-1 px-4 py-5 sm:px-6 sm:py-6 max-w-7xl w-full mx-auto min-w-0 overflow-x-clip"
          )}
        >
          {children}
        </div>
      </SidebarInset>

      <AddAccountDialog
        open={addAccountOpen}
        onOpenChange={onAddAccountOpenChange}
        accounts={accounts}
        onCreated={onAccountCreated}
      />

      <GlobalSearchDialog
        open={searchOpen}
        onOpenChange={setSearchOpen}
        selectedAccountId={selectedAccountId}
        accounts={accounts}
      />
    </SidebarProvider>
  )
}
