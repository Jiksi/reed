import { createFileRoute, Navigate } from "@tanstack/react-router"
import { useReedAuth } from "@/components/ReedAppContext"
import { LoginPage } from "@/pages/LoginPage"

export const Route = createFileRoute("/app/login")({
  validateSearch: (search: Record<string, unknown>): { next?: string } => ({
    next: typeof search.next === "string" ? search.next : undefined,
  }),
  component: AppLoginRoute,
})

function AppLoginRoute() {
  const { authStatus, refreshAuth } = useReedAuth()
  const { next } = Route.useSearch()

  if (!authStatus) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center text-sm text-muted-foreground">
        …
      </div>
    )
  }

  const isAuthed = !authStatus.auth_required || authStatus.authenticated
  if (isAuthed) {
    return <Navigate to="/app" replace />
  }

  return <LoginPage authStatus={authStatus} nextParam={next} onLoggedIn={refreshAuth} />
}
