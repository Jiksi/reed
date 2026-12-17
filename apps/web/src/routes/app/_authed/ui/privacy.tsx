import { createFileRoute } from "@tanstack/react-router"
import { PrivacyPage } from "@/pages/PrivacyPage"

export const Route = createFileRoute("/app/_authed/ui/privacy")({
  component: PrivacyPage,
})
