import { createFileRoute } from "@tanstack/react-router"
import { McpPage } from "@/pages/McpPage"

export const Route = createFileRoute("/app/_authed/ui/mcp")({
  component: McpPage,
})
