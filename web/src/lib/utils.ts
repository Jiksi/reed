import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export function formatUnixDate(ts?: number): string {
  if (!ts) return "—"
  return new Date(ts * 1000).toLocaleString("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  })
}

export function formatRelativeTime(ts?: number): string {
  if (!ts) return "—"
  const diff = Math.floor(Date.now() / 1000) - ts
  if (diff < 60) return "Baru saja"
  if (diff < 3600) return `${Math.floor(diff / 60)}m lalu`
  if (diff < 86400) return `${Math.floor(diff / 3600)}j lalu`
  if (diff < 86400 * 30) return `${Math.floor(diff / 86400)}h lalu`
  return new Date(ts * 1000).toLocaleDateString("id-ID", { dateStyle: "medium" })
}

export function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return ""
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}
