import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react"
import { useNavigate } from "@tanstack/react-router"
import { api, type AccountWithStatus, type AuthStatus, type SyncJob, type WAStatus } from "@/lib/api"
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
  accounts: AccountWithStatus[]
  setAccounts: React.Dispatch<React.SetStateAction<AccountWithStatus[]>>
  selectedAccountId: string
  setSelectedAccountId: (accountId: string) => void
  refreshAccounts: () => Promise<AccountWithStatus[]>
  addAccountOpen: boolean
  setAddAccountOpen: React.Dispatch<React.SetStateAction<boolean>>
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
  const [accounts, setAccounts] = useState<AccountWithStatus[]>([])
  const [selectedAccountId, setSelectedAccountIdState] = useState<string>("all")
  const [addAccountOpen, setAddAccountOpen] = useState(false)
  const [paused, setPaused] = useState(false)
  const [syncJobs, setSyncJobs] = useState<SyncJob[]>([])
  const [lastEventTick, setLastEventTick] = useState(0)

  const setSelectedAccountId = useCallback((accountId: string) => {
    setSelectedAccountIdState(accountId || "all")
  }, [])

  const refreshAccounts = useCallback(async () => {
    try {
      const res = await api.accounts()
      const list = res.accounts ?? []
      setAccounts(list)
      setSelectedAccountIdState((prev) => {
        if (prev !== "all" && !list.some((a) => a.id === prev)) {
          return "all"
        }
        return prev
      })
      return list
    } catch {
      return []
    }
  }, [])

  useEffect(() => {
    api
      .overview()
      .then((res) => {
        setWAStatus(res.wa_status)
        if (res.accounts) {
          setAccounts(res.accounts)
        }
        setPaused(res.stats.paused)
        setSyncJobs(res.recent_jobs)
      })
      .catch(() => {})
  }, [])

  const handleEvent = useCallback(
    (type: ReedEventType, payload: any) => {
      if (type === "wa_status" && payload) {
        const st = payload as WAStatus
        const accId = st.account_id || "default"
        setAccounts((prev) => {
          if (prev.length === 0) return prev
          let found = false
          const next = prev.map((acc) => {
            if (acc.id !== accId) return acc
            found = true
            return {
              ...acc,
              phone: st.phone || acc.phone,
              push_name: st.push_name || acc.push_name,
              status: { ...st, account_id: acc.id },
            }
          })
          return found ? next : prev
        })
        if (accId === "default") {
          setWAStatus(st)
        }
      } else if (type === "accounts_snapshot" && Array.isArray(payload)) {
        const list = payload as AccountWithStatus[]
        setAccounts(list)
        setSelectedAccountIdState((prev) => {
          if (prev !== "all" && !list.some((a) => a.id === prev)) {
            return "all"
          }
          return prev
        })
        const def = list.find((a) => a.id === "default") ?? list[0]
        if (def?.status) {
          setWAStatus(def.status)
        }
      } else if (type === "accounts_updated") {
        invalidateCache("directory:")
        invalidateCache("messages:")
        setLastEventTick((n) => n + 1)
        void refreshAccounts()
      } else if (type === "paused_changed" && typeof payload?.paused === "boolean") {
        setPaused(payload.paused)
      } else if (
        type === "directory_updated" ||
        type === "whitelist_updated" ||
        type === "groups_updated"
      ) {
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
    },
    [refreshAccounts]
  )

  useReedEvents(handleEvent, true)

  const effectiveWAStatus = useMemo(() => {
    if (selectedAccountId !== "all") {
      const acc = accounts.find((a) => a.id === selectedAccountId)
      if (acc?.status) return acc.status
    }
    const connected = accounts.find((a) => a.status?.state === "connected")
    if (connected) return connected.status
    const def = accounts.find((a) => a.id === "default") ?? accounts[0]
    return def?.status ?? waStatus
  }, [accounts, selectedAccountId, waStatus])

  const activeJobs = useMemo(
    () => syncJobs.filter((j) => j.status === "running" || j.status === "queued"),
    [syncJobs]
  )

  return (
    <ReedWorkspaceContext.Provider
      value={{
        waStatus: effectiveWAStatus,
        setWAStatus,
        accounts,
        setAccounts,
        selectedAccountId,
        setSelectedAccountId,
        refreshAccounts,
        addAccountOpen,
        setAddAccountOpen,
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
