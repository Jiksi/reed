import { createFileRoute, Navigate } from "@tanstack/react-router"

export const Route = createFileRoute("/app/_authed/$")({
  component: () => <Navigate to="/app" replace />,
})
