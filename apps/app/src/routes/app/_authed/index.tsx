import { createFileRoute } from "@tanstack/react-router"
import { useReedWorkspace } from "@/components/ReedAppContext"
import { DashboardPage } from "@/pages/DashboardPage"

export const Route = createFileRoute("/app/_authed/")({
  component: AppDashboardRoute,
})

function AppDashboardRoute() {
  const {
    waStatus,
    accounts,
    selectedAccountId,
    setSelectedAccountId,
    setAccounts,
    refreshAccounts,
    setAddAccountOpen,
    syncJobs,
    setSyncJobs,
    setWAStatus,
  } = useReedWorkspace()

  return (
    <DashboardPage
      waStatus={waStatus}
      accounts={accounts}
      selectedAccountId={selectedAccountId}
      onSelectAccount={setSelectedAccountId}
      onAccountsUpdated={setAccounts}
      onRefreshAccounts={refreshAccounts}
      onOpenAddAccount={() => setAddAccountOpen(true)}
      syncJobs={syncJobs}
      onJobsUpdated={setSyncJobs}
      onWAStatusUpdated={setWAStatus}
    />
  )
}
