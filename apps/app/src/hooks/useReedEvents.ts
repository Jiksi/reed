import { useEffect, useRef } from "react"

export type ReedEventType =
  | "wa_status"
  | "accounts_snapshot"
  | "accounts_updated"
  | "sync_progress"
  | "new_message"
  | "directory_updated"
  | "whitelist_updated"
  | "groups_updated"
  | "settings_updated"
  | "connectors_updated"
  | "paused_changed"

export function useReedEvents(
  onEvent: (type: ReedEventType, payload: any) => void,
  enabled = true
) {
  const handlerRef = useRef(onEvent)
  handlerRef.current = onEvent

  useEffect(() => {
    if (!enabled) return
    const es = new EventSource("/api/admin/events")
    const types: ReedEventType[] = [
      "wa_status",
      "accounts_snapshot",
      "accounts_updated",
      "sync_progress",
      "new_message",
      "directory_updated",
      "whitelist_updated",
      "groups_updated",
      "settings_updated",
      "connectors_updated",
      "paused_changed",
    ]

    const listeners = types.map((t) => {
      const fn = (e: MessageEvent) => {
        try {
          const parsed = JSON.parse(e.data)
          handlerRef.current(t, parsed.payload ?? parsed)
        } catch {
          // ignore malformed SSE chunk
        }
      }
      es.addEventListener(t, fn)
      return [t, fn] as const
    })

    return () => {
      for (const [t, fn] of listeners) {
        es.removeEventListener(t, fn)
      }
      es.close()
    }
  }, [enabled])
}
