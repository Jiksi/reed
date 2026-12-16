import { lazy, Suspense, useCallback, useEffect, useMemo, useState } from "react"
import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom"
import { Toaster } from "sonner"
import { api, SyncJob, WAStatus } from "@/lib/api"
import { invalidateCache } from "@/lib/cache"
import { ReedEventType, useReedEvents } from "@/hooks/useReedEvents"
import { AppShell } from "@/components/AppShell"
import { LanguageProvider } from "@/components/LanguageProvider"
import { ThemeProvider } from "@/components/ThemeProvider"

const DashboardPage = lazy(() =>
  import("@/pages/DashboardPage").then((m) => ({ default: m.DashboardPage }))
)
const WhitelistPage = lazy(() =>
  import("@/pages/WhitelistPage").then((m) => ({ default: m.WhitelistPage }))
)
const ChatsPage = lazy(() =>
  import("@/pages/ChatsPage").then((m) => ({ default: m.ChatsPage }))
)
const McpPage = lazy(() => import("@/pages/McpPage").then((m) => ({ default: m.McpPage })))
const ConnectorsPage = lazy(() =>
  import("@/pages/ConnectorsPage").then((m) => ({ default: m.ConnectorsPage }))
)
const PrivacyPage = lazy(() =>
  import("@/pages/PrivacyPage").then((m) => ({ default: m.PrivacyPage }))
)
const AuditPage = lazy(() => import("@/pages/AuditPage").then((m) => ({ default: m.AuditPage })))

function RouteFallback() {
  return (
    <div className="flex flex-1 items-center justify-center py-16 text-sm text-muted-foreground">
      …
    </div>
  )
}

export function App() {
  const [waStatus, setWAStatus] = useState<WAStatus>({ state: "disconnected" })
  const [paused, setPaused] = useState(false)
  const [syncJobs, setSyncJobs] = useState<SyncJob[]>([])
  const [lastEventTick, setLastEventTick] = useState(0)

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
    } else if (type === "directory_updated" || type === "whitelist_updated") {
      invalidateCache("directory:")
      setLastEventTick((n) => n + 1)
    } else if (type === "settings_updated") {
      invalidateCache("settings")
    } else if (type === "new_message") {
      invalidateCache("messages:")
      invalidateCache("directory:")
      setLastEventTick((n) => n + 1)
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
      if (incoming.status === "completed") {
        invalidateCache("directory:")
        invalidateCache("messages:")
        setLastEventTick((n) => n + 1)
      }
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
            <Suspense fallback={<RouteFallback />}>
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
                <Route
                  path="/ui/chats"
                  element={<ChatsPage waStatus={waStatus} eventTick={lastEventTick} />}
                />
                <Route path="/ui/mcp" element={<McpPage />} />
                <Route path="/ui/connectors" element={<ConnectorsPage />} />
                <Route path="/ui/privacy" element={<PrivacyPage />} />
                <Route path="/ui/audit" element={<AuditPage />} />
                <Route path="*" element={<Navigate to="/" replace />} />
              </Routes>
            </Suspense>
          </AppShell>
        </BrowserRouter>
        <Toaster richColors position="bottom-right" />
      </LanguageProvider>
    </ThemeProvider>
  )
}

export default App
