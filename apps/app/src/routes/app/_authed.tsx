import { useEffect, useRef } from "react"
import { createFileRoute, Outlet, useLocation, useNavigate } from "@tanstack/react-router"
import { AppShell } from "@/components/AppShell"
import { ReedLogo } from "@/components/ReedLogo"
import {
  ReedWorkspaceProvider,
  useReedAuth,
  useReedWorkspace,
} from "@/components/ReedAppContext"
import { Skeleton } from "@/components/ui/skeleton"

export const Route = createFileRoute("/app/_authed")({
  component: AppAuthedLayoutRoute,
})

function AppAuthedLayoutRoute() {
  const { authStatus, signOut } = useReedAuth()
  const location = useLocation()
  const navigate = useNavigate()
  const redirectedToRef = useRef<string | null>(null)

  const isAuthed = Boolean(authStatus && (!authStatus.auth_required || authStatus.authenticated))
  const currentTarget = `${location.pathname}${location.searchStr || ""}`
  const nextTarget =
    currentTarget && currentTarget.startsWith("/app") && !currentTarget.startsWith("/app/login")
      ? currentTarget
      : "/app"

  useEffect(() => {
    if (!authStatus || isAuthed) {
      redirectedToRef.current = null
      return
    }
    if (redirectedToRef.current === nextTarget) {
      return
    }
    redirectedToRef.current = nextTarget
    void navigate({ to: "/app/login", search: { next: nextTarget }, replace: true })
  }, [authStatus, isAuthed, navigate, nextTarget])

  if (!authStatus || !isAuthed) {
    return (
      <div className="min-h-screen bg-background flex flex-col items-center justify-center gap-3">
        <ReedLogo className="size-10 animate-pulse" />
        <Skeleton className="h-3 w-28" />
      </div>
    )
  }

  return (
    <ReedWorkspaceProvider>
      <AuthedShellWrapper
        authRequired={authStatus.auth_required}
        onSignedOut={signOut}
      />
    </ReedWorkspaceProvider>
  )
}

function AuthedShellWrapper({
  authRequired,
  onSignedOut,
}: {
  authRequired: boolean
  onSignedOut: () => void
}) {
  const {
    waStatus,
    accounts,
    selectedAccountId,
    setSelectedAccountId,
    addAccountOpen,
    setAddAccountOpen,
    setAccounts,
    refreshAccounts,
    paused,
    activeJobs,
    setPaused,
  } = useReedWorkspace()

  return (
    <AppShell
      waStatus={waStatus}
      accounts={accounts}
      selectedAccountId={selectedAccountId}
      onSelectedAccountChange={setSelectedAccountId}
      addAccountOpen={addAccountOpen}
      onAddAccountOpenChange={setAddAccountOpen}
      onAccountCreated={(created) => {
        setAccounts((prev) => {
          const exists = prev.some((a) => a.id === created.id)
          return exists ? prev.map((a) => (a.id === created.id ? created : a)) : [...prev, created]
        })
        void refreshAccounts()
      }}
      paused={paused}
      activeJobs={activeJobs}
      onPausedChange={setPaused}
      authRequired={authRequired}
      onSignedOut={onSignedOut}
    >
      <Outlet />
    </AppShell>
  )
}
