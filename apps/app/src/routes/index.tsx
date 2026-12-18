import { createFileRoute, redirect } from "@tanstack/react-router"

// The dashboard lives under /app. The landing page and docs are a separate
// project (apps/site), so the root of a self-hosted instance goes to /app.
export const Route = createFileRoute("/")({
  beforeLoad: () => {
    throw redirect({ to: "/app", replace: true })
  },
})
