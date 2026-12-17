import { createFileRoute, redirect } from "@tanstack/react-router"

export const Route = createFileRoute("/app/_authed/$")({
  beforeLoad: () => {
    throw redirect({ to: "/app", replace: true })
  },
})
