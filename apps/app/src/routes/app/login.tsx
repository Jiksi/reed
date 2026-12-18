import { useEffect, useRef } from "react"
import { createFileRoute, useNavigate } from "@tanstack/react-router"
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
  const navigate = useNavigate()
  const redirectedRef = useRef(false)

  const isAuthed = Boolean(authStatus && (!authStatus.auth_required || authStatus.authenticated))

  useEffect(() => {
    if (!isAuthed) {
      redirectedRef.current = false
      return
    }
    if (redirectedRef.current) {
      return
    }
    redirectedRef.current = true
    void navigate({ to: "/app", replace: true })
  }, [isAuthed, navigate])

  if (!authStatus || isAuthed) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center text-sm text-muted-foreground">
        …
      </div>
    )
  }

  return <LoginPage authStatus={authStatus} nextParam={next} onLoggedIn={refreshAuth} />
}
