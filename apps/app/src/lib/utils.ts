import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"
import type { Language } from "@/lib/i18n"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export function formatUnixDate(ts?: number, lang: Language = "id"): string {
  if (!ts) return "—"
  return new Date(ts * 1000).toLocaleString(lang === "en" ? "en-US" : "id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  })
}

export function formatRelativeTime(ts?: number, lang: Language = "id"): string {
  if (!ts) return "—"
  const diff = Math.floor(Date.now() / 1000) - ts
  if (lang === "en") {
    if (diff < 60) return "Just now"
    if (diff < 3600) return `${Math.floor(diff / 60)}m ago`
    if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`
    if (diff < 86400 * 30) return `${Math.floor(diff / 86400)}d ago`
    return new Date(ts * 1000).toLocaleDateString("en-US", { dateStyle: "medium" })
  }
  if (diff < 60) return "Baru saja"
  if (diff < 3600) return `${Math.floor(diff / 60)}m lalu`
  if (diff < 86400) return `${Math.floor(diff / 3600)}j lalu`
  if (diff < 86400 * 30) return `${Math.floor(diff / 86400)}h lalu`
  return new Date(ts * 1000).toLocaleDateString("id-ID", { dateStyle: "medium" })
}

export function formatNumber(value: number, lang: Language = "id"): string {
  return value.toLocaleString(lang === "en" ? "en-US" : "id-ID")
}

export function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return ""
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}
