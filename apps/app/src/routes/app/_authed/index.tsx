import { createFileRoute } from "@tanstack/react-router"
import { useReedWorkspace } from "@/components/ReedAppContext"
import { DashboardPage } from "@/pages/DashboardPage"

export const Route = createFileRoute("/app/_authed/")({
  component: AppDashboardRoute,
})

function AppDashboardRoute() {
  const { waStatus, syncJobs, setSyncJobs, setWAStatus } = useReedWorkspace()

  return (
    <DashboardPage
      waStatus={waStatus}
      syncJobs={syncJobs}
      onJobsUpdated={setSyncJobs}
      onWAStatusUpdated={setWAStatus}
    />
  )
}
