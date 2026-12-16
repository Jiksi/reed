import { useCallback, useEffect, useMemo, useState } from "react"
import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom"
import { Toaster } from "sonner"
import { api, SyncJob, WAStatus } from "@/lib/api"
import { ReedEventType, useReedEvents } from "@/hooks/useReedEvents"
import { AppShell } from "@/components/AppShell"
import { LanguageProvider } from "@/components/LanguageProvider"
import { ThemeProvider } from "@/components/ThemeProvider"
import { AuditPage } from "@/pages/AuditPage"
import { ChatsPage } from "@/pages/ChatsPage"
import { ConnectorsPage } from "@/pages/ConnectorsPage"
import { DashboardPage } from "@/pages/DashboardPage"
import { McpPage } from "@/pages/McpPage"
import { PrivacyPage } from "@/pages/PrivacyPage"
import { WhitelistPage } from "@/pages/WhitelistPage"

export function App() {
  const [waStatus, setWAStatus] = useState<WAStatus>({ state: "disconnected" })
  const [paused, setPaused] = useState(false)
  const [syncJobs, setSyncJobs] = useState<SyncJob[]>([])

  useEffect(() => {
    api
      .overview()
      .then((res) => {
        setWAStatus(res.wa_status)
        setPaused(res.stats.paused)
        setSyncJobs(res.recent_jobs)
      })
      .catch(() => {})
  }, [])

  const handleEvent = useCallback((type: ReedEventType, payload: any) => {
    if (type === "wa_status" && payload) {
      setWAStatus(payload as WAStatus)
    } else if (type === "paused_changed" && typeof payload?.paused === "boolean") {
      setPaused(payload.paused)
    } else if (type === "sync_progress" && payload?.id) {
      const incoming = payload as SyncJob
      setSyncJobs((prev) => {
        const idx = prev.findIndex((j) => j.id === incoming.id)
        if (idx >= 0) {
          const copy = [...prev]
          copy[idx] = incoming
          return copy
        }
        return [incoming, ...prev]
      })
    }
  }, [])

  useReedEvents(handleEvent)

  const activeJobs = useMemo(
    () => syncJobs.filter((j) => j.status === "running" || j.status === "queued"),
    [syncJobs]
  )

  return (
    <ThemeProvider>
      <LanguageProvider>
        <BrowserRouter>
          <AppShell
            waStatus={waStatus}
            paused={paused}
            activeJobs={activeJobs}
            onPausedChange={setPaused}
          >
            <Routes>
              <Route
                path="/"
                element={
                  <DashboardPage
                    waStatus={waStatus}
                    syncJobs={syncJobs}
                    onJobsUpdated={setSyncJobs}
                    onWAStatusUpdated={setWAStatus}
                  />
                }
              />
              <Route
                path="/ui/whitelist"
                element={
                  <WhitelistPage
                    waStatus={waStatus}
                    syncJobs={syncJobs}
                    onJobsUpdated={setSyncJobs}
                  />
                }
              />
              <Route path="/ui/chats" element={<ChatsPage waStatus={waStatus} />} />
              <Route path="/ui/mcp" element={<McpPage />} />
              <Route path="/ui/connectors" element={<ConnectorsPage />} />
              <Route path="/ui/privacy" element={<PrivacyPage />} />
              <Route path="/ui/audit" element={<AuditPage />} />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          </AppShell>
        </BrowserRouter>
        <Toaster richColors position="bottom-right" />
      </LanguageProvider>
    </ThemeProvider>
  )
}

export default App
