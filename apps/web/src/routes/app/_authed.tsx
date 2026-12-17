import { createFileRoute, Navigate, Outlet, useLocation } from "@tanstack/react-router"
import { AppShell } from "@/components/AppShell"
import {
  ReedWorkspaceProvider,
  useReedAuth,
  useReedWorkspace,
} from "@/components/ReedAppContext"

export const Route = createFileRoute("/app/_authed")({
  component: AppAuthedLayoutRoute,
})

function AppAuthedLayoutRoute() {
  const { authStatus, signOut } = useReedAuth()
  const location = useLocation()

  if (!authStatus) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center text-sm text-muted-foreground">
        …
      </div>
    )
  }

  const isAuthed = !authStatus.auth_required || authStatus.authenticated
  if (!isAuthed) {
    const currentTarget = `${location.pathname}${location.searchStr || ""}`
    const nextTarget =
      currentTarget && currentTarget.startsWith("/app") && !currentTarget.startsWith("/app/login")
        ? currentTarget
        : "/app"
    return <Navigate to="/app/login" search={{ next: nextTarget }} replace />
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
  const { waStatus, paused, activeJobs, setPaused } = useReedWorkspace()

  return (
    <AppShell
      waStatus={waStatus}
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
