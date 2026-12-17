import { createFileRoute, Outlet } from "@tanstack/react-router"
import { ReedAuthProvider } from "@/components/ReedAppContext"

export const Route = createFileRoute("/app")({
  ssr: false,
  head: () => ({
    meta: [{ title: "reed — WhatsApp Read-Only MCP" }],
  }),
  component: AppLayoutRoute,
})

function AppLayoutRoute() {
  return (
    <ReedAuthProvider>
      <Outlet />
    </ReedAuthProvider>
  )
}
