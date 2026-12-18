import { createFileRoute } from "@tanstack/react-router"
import { ConnectorsPage } from "@/pages/ConnectorsPage"

export const Route = createFileRoute("/app/_authed/ui/connectors")({
  component: ConnectorsPage,
})
