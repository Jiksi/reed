import { createFileRoute } from "@tanstack/react-router"
import { useReedWorkspace } from "@/components/ReedAppContext"
import { WhitelistPage } from "@/pages/WhitelistPage"

export const Route = createFileRoute("/app/_authed/ui/whitelist")({
  component: AppWhitelistRoute,
})

function AppWhitelistRoute() {
  const { waStatus, syncJobs, setSyncJobs } = useReedWorkspace()

  return (
    <WhitelistPage
      waStatus={waStatus}
      syncJobs={syncJobs}
      onJobsUpdated={setSyncJobs}
    />
  )
}
