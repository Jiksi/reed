import { createFileRoute } from "@tanstack/react-router"
import { AuditPage } from "@/pages/AuditPage"

export const Route = createFileRoute("/app/_authed/ui/audit")({
  component: AuditPage,
})
