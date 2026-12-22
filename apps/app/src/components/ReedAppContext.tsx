import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react"
import { useNavigate } from "@tanstack/react-router"
import { api, type AuthStatus, type SyncJob, type WAStatus } from "@/lib/api"
import { invalidateCache } from "@/lib/cache"
import { type ReedEventType, useReedEvents } from "@/hooks/useReedEvents"

interface ReedAuthContextValue {
  authStatus: AuthStatus | null
  refreshAuth: () => Promise<void>
  signOut: () => Promise<void>
}

const ReedAuthContext = createContext<ReedAuthContextValue | null>(null)

export function ReedAuthProvider({ children }: { children: React.ReactNode }) {
  const navigate = useNavigate()
  const [authStatus, setAuthStatus] = useState<AuthStatus | null>(null)

  const refreshAuth = useCallback(async () => {
    try {
      const status = await api.authStatus()
      setAuthStatus(status)
    } catch {
      setAuthStatus({
        auth_required: true,
        authenticated: false,
        passkey_count: 0,
        invite_command: "reed owner invite",
      })
    }
  }, [])

  useEffect(() => {
    void refreshAuth()
  }, [refreshAuth])

  useEffect(() => {
    const onUnauthorized = () => {
      setAuthStatus((prev) =>
        prev ? { ...prev, auth_required: true, authenticated: false } : prev
      )
    }
    window.addEventListener("reed:unauthorized", onUnauthorized)
    return () => window.removeEventListener("reed:unauthorized", onUnauthorized)
  }, [])

  const signOut = useCallback(async () => {
    try {
      await api.authLogout()
    } catch {
      // ignore logout network errors
    }
    await refreshAuth()
    await navigate({ to: "/app/login", search: { next: "/app" }, replace: true })
  }, [navigate, refreshAuth])

  return (
    <ReedAuthContext.Provider value={{ authStatus, refreshAuth, signOut }}>
      {children}
    </ReedAuthContext.Provider>
  )
}

export function useReedAuth() {
  const ctx = useContext(ReedAuthContext)
  if (!ctx) {
    throw new Error("useReedAuth must be used within ReedAuthProvider")
  }
  return ctx
}

interface ReedWorkspaceContextValue {
  waStatus: WAStatus
  setWAStatus: React.Dispatch<React.SetStateAction<WAStatus>>
  paused: boolean
  setPaused: React.Dispatch<React.SetStateAction<boolean>>
  syncJobs: SyncJob[]
  setSyncJobs: React.Dispatch<React.SetStateAction<SyncJob[]>>
  activeJobs: SyncJob[]
  lastEventTick: number
}

const ReedWorkspaceContext = createContext<ReedWorkspaceContextValue | null>(null)

export function ReedWorkspaceProvider({ children }: { children: React.ReactNode }) {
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
    } else if (type === "directory_updated" || type === "whitelist_updated" || type === "groups_updated") {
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

  useReedEvents(handleEvent, true)

  const activeJobs = useMemo(
    () => syncJobs.filter((j) => j.status === "running" || j.status === "queued"),
    [syncJobs]
  )

  return (
    <ReedWorkspaceContext.Provider
      value={{
        waStatus,
        setWAStatus,
        paused,
        setPaused,
        syncJobs,
        setSyncJobs,
        activeJobs,
        lastEventTick,
      }}
    >
      {children}
    </ReedWorkspaceContext.Provider>
  )
}

export function useReedWorkspace() {
  const ctx = useContext(ReedWorkspaceContext)
  if (!ctx) {
    throw new Error("useReedWorkspace must be used within ReedWorkspaceProvider")
  }
  return ctx
}
