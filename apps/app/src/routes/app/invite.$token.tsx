import { createFileRoute } from "@tanstack/react-router"
import { useReedAuth } from "@/components/ReedAppContext"
import { InvitePage } from "@/pages/InvitePage"

export const Route = createFileRoute("/app/invite/$token")({
  component: AppInviteRoute,
})

function AppInviteRoute() {
  const { token } = Route.useParams()
  const { refreshAuth } = useReedAuth()

  return <InvitePage token={token} onLoggedIn={refreshAuth} />
}
